package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const viewerNonce = "12345678-1234-4234-9234-123456789013"

func incomingHost(ctx context.Context, t *testing.T, known bool) (*Devices, request, signaling.Decision) {
	t.Helper()
	host, viewer := registeredHost(ctx, hostSetup{test: t, automatic: true})
	req, decision := incomingRequest(ctx, t, host, viewer, sampleNonce, known)

	return host, req, decision
}

func incomingRequest(ctx context.Context, t *testing.T, host *Devices, viewer ed25519.PrivateKey, local string, known bool) (request, signaling.Decision) {
	t.Helper()

	return incomingWith(ctx, t, host, viewer, local, known, host.Inspect)
}

type inspector func(context.Context, string, signaling.Incoming) (authentication.Proof, signaling.Decision, error)

func incomingWith(ctx context.Context, t *testing.T, host *Devices, viewer ed25519.PrivateKey, local string, known bool, inspect inspector) (request, signaling.Decision) {
	t.Helper()
	self := authentication.Identity(host.profile.key)
	device := authentication.Identity(viewer)

	invite, commit, err := authentication.Invite(host.profile.origin, device, self.ID, viewerNonce)
	if err != nil {
		t.Fatal(err)
	}

	device.Binding = testBinding
	msg := signaling.Incoming{Type: "request", Device: device, Nonce: viewerNonce, Commitment: commit}

	proof, _, err := inspect(ctx, local, msg)
	if err != nil {
		t.Fatal(err)
	}

	self.Binding = testBinding

	reveal, code, err := invite.Reveal(viewer, self, local, proof, known)
	if err != nil {
		t.Fatal(err)
	}

	_, decision, err := inspect(ctx, local, signaling.Incoming{Type: "viewerKey", Proof: reveal})
	if err != nil || decision.Code != code {
		t.Fatal("両端の照合結果が一致しない", err)
	}

	check := comparison{proof: verification{receipt: reveal.Signature}}
	signature := ed25519.Sign(viewer, check.confirmation())
	req := request{Device: device, Action: "consent", Exchange: exchange{Local: local}}
	req.Exchange.Proof.Signature = base64.RawURLEncoding.EncodeToString(signature)

	return req, decision
}

func TestIncomingUnknown(t *testing.T) {
	_, _, decision := incomingHost(t.Context(), t, false)
	if !decision.Compare || decision.Automatic || decision.Code == "" {
		t.Fatal("片側だけの登録で照合を省略した")
	}
}

func TestIncomingOtherSocket(t *testing.T) {
	host, req, _ := incomingHost(t.Context(), t, true)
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
	host, req, _ := incomingHost(ctx, t, true)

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
	host, req, _ := incomingHost(t.Context(), t, true)
	req.Action = "checked"

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var outcome result

	reply, local := host.Handle(string(raw), true)
	if json.Unmarshal([]byte(reply), &outcome) != nil || !outcome.Failed || local != "" {
		t.Fatal("画面が相手の確認を代行できた")
	}
}

func TestIncomingWithdrawn(t *testing.T) {
	host, req, _ := incomingHost(t.Context(), t, true)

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
	host, req, _ := incomingHost(t.Context(), t, true)

	_, _, err := host.Inspect(t.Context(), sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || !host.StartHost(sampleNonce) {
		t.Fatal("画面の追加要求なしで自動許可を確定できない", err)
	}
}

func TestIncomingConsent(t *testing.T) {
	host, req, _ := incomingHost(t.Context(), t, false)

	_, decision, err := host.Inspect(t.Context(), sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || decision.Ready {
		t.Fatal("手動許可の待機に失敗した", err)
	}

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var outcome result

	reply, local := host.Handle(string(raw), true)
	if json.Unmarshal([]byte(reply), &outcome) != nil || outcome.Failed || !outcome.Ready || local != sampleNonce || !host.StartHost(local) {
		t.Fatal("画面からの許可で共有を開始できない")
	}
}

func TestConcurrentConsent(t *testing.T) {
	ctx := t.Context()
	host, req, _ := incomingHost(ctx, t, false)

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	reply := make(chan string, 1)
	go func() {
		payload, _ := host.Handle(string(raw), true)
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
