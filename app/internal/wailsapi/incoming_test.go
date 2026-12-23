package wailsapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const busyWindow = true

func TestIncomingUnknown(t *testing.T) {
	_, received := incomingHost(t.Context(), incomingCase{test: t, known: false})

	decision := received.decision
	if !decision.Compare || decision.Automatic || decision.Code == "" {
		t.Fatal("片側だけの登録で照合を省略した")
	}
}

func TestIncomingOtherSocket(t *testing.T) {
	host, received := incomingHost(t.Context(), incomingCase{test: t, known: true})
	req := received.req
	other, cancel := context.WithCancel(t.Context())
	defer cancel()

	_, _, err := host.Inspect(other, sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err == nil {
		t.Fatal("別の通信で確認を受け付けた")
	}
}

func TestIncomingCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	host, received := incomingHost(ctx, incomingCase{test: t, known: true})
	req := received.req

	_, decision, err := host.Inspect(ctx, sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || !decision.Ready {
		t.Fatal("登録済みの端末を確認できない", err)
	}

	cancel()

	if host.StartHost(sampleNonce) {
		t.Fatal("取り消した通信の許可で共有を開始した")
	}
}

func TestIncomingFromUI(t *testing.T) {
	host, received := incomingHost(t.Context(), incomingCase{test: t, known: true})
	req := received.req
	req.Action = "checked"

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var outcome result

	reply, local := host.Handle(string(raw), busyWindow)
	if json.Unmarshal([]byte(reply), &outcome) != nil || !outcome.Failed || local != "" {
		t.Fatal("画面が相手の確認を代行できた")
	}
}

func TestIncomingWithdrawn(t *testing.T) {
	host, received := incomingHost(t.Context(), incomingCase{test: t, known: true})
	req := received.req

	_, decision, err := host.Inspect(t.Context(), sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || !decision.Ready {
		t.Fatal("自動許可に進めない", err)
	}

	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if host.StartHost(sampleNonce) {
		t.Fatal("撤回後に以前の自動許可で共有を承認した")
	}
}

func TestIncomingAutomatic(t *testing.T) {
	host, received := incomingHost(t.Context(), incomingCase{test: t, known: true})
	req := received.req

	_, _, err := host.Inspect(t.Context(), sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || !host.StartHost(sampleNonce) {
		t.Fatal("画面の追加要求なしで自動許可を確定できない", err)
	}
}

func TestIncomingConsent(t *testing.T) {
	host, received := incomingHost(t.Context(), incomingCase{test: t, known: false})
	req := received.req

	_, decision, err := host.Inspect(t.Context(), sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || decision.Ready {
		t.Fatal("手動許可の待機に失敗した", err)
	}

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var outcome result

	reply, local := host.Handle(string(raw), busyWindow)
	if json.Unmarshal([]byte(reply), &outcome) != nil || outcome.Failed || !outcome.Ready || local != sampleNonce || !host.StartHost(local) {
		t.Fatal("画面からの許可で共有を開始できない")
	}
}

func TestConcurrentConsent(t *testing.T) {
	ctx := t.Context()
	host, received := incomingHost(ctx, incomingCase{test: t, known: false})
	req := received.req

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	reply := make(chan string, 1)
	go func() {
		payload, _ := host.Handle(string(raw), busyWindow)
		reply <- payload
	}()
	_, decision, err := host.Inspect(ctx, sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})

	var outcome result
	if json.Unmarshal([]byte(<-reply), &outcome) != nil || outcome.Failed || err != nil {
		t.Fatal("双方の確認を受理できない", err)
	}

	if decision.Ready == outcome.Ready {
		t.Fatal("双方の確認のうち最後の一方だけが開始を通知する必要がある")
	}
}
