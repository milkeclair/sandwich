package signaling

import (
	"context"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func TestBeginOnce(t *testing.T) {
	client := New("https://example.org/")
	client.active = &connection{host: true, nonce: "current", notify: func(string, string) {}}
	starts := 0
	client.Start = func(string, func(string)) { starts++ }
	client.Begin("current")
	client.Begin("current")

	if starts != 1 {
		t.Fatal("同じ通信の開始回数", starts)
	}
}

func TestBeginStale(t *testing.T) {
	client := New("https://example.org/")
	client.active = &connection{host: true, nonce: "new", notify: func(string, string) {}}
	client.Start = func(string, func(string)) { t.Fatal("以前の通信で共有を始めた") }
	client.Begin("previous")
}

func TestBeginReleased(t *testing.T) {
	client := New("https://example.org/")
	client.active = &connection{host: true, nonce: "current", notify: func(string, string) {}}
	client.Start = func(string, func(string)) { t.Fatal("終了した通信で共有を始めた") }
	client.active.release(&client.mu, client.CancelPending)
	client.Begin("current")
}

func TestBeginBeforeWindow(t *testing.T) {
	client := New("https://example.org/")
	start := &startup{}
	link := &connection{host: true, nonce: "current", notify: start.notify}
	client.active = link
	client.Inspect = func(context.Context, string, Incoming) (authentication.Proof, Decision, error) {
		return authentication.Proof{}, Decision{Ready: true}, nil
	}
	client.Start = func(local string, reply func(string)) {
		if local != "current" {
			t.Fatal("開始対象が違う")
		}

		reply("active")
	}

	_, reason := client.incoming(t.Context(), packet{link: link, socket: nil, flow: nil, payload: []byte(`{"type":"checked"}`)})
	if reason != "" || len(start.pending) != 2 || start.pending[0].Kind != "starting" || start.pending[1].Kind != "host" {
		t.Fatal("画面の準備中に開始と結果が順に記録されない")
	}
}

func TestAttachDuringSharing(t *testing.T) {
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := New("https://example.org/")
	start := &startup{cancel: cancel}
	client.startup = start
	client.active = &connection{startup: start, cancel: cancel, host: true}
	start.notify("starting", "current")
	start.notify("host", `{"kind":"active","id":"current"}`)
	client.finish(client.active, ending{reason: "ended", notify: func(string, string) {}})

	if client.startup != start || len(start.pending) != 3 {
		t.Fatal("仲介通信だけが先に終了し、画面が共有状態を引き継げない")
	}
}

func TestRevokedBeforeAttach(t *testing.T) {
	start := &startup{}
	start.notify("starting", "current")

	if start.keepSharing("revoked") {
		t.Fatal("失効通知を受けても共有の引継ぎが残った")
	}
}

func TestLockedBeforeConsent(t *testing.T) {
	client := New("https://example.org/")
	client.active = &connection{host: true, nonce: "current", notify: func(string, string) {}, out: make(chan string, 1)}
	client.CanShare = func() bool { return false }
	client.Start = func(string, func(string)) {
		t.Fatal("手動許可の直前にロックした画面で共有準備を始めた")
	}
	client.Begin("current")

	select {
	case msg := <-client.active.out:
		if msg != `{"type":"reject","reason":"screen_unavailable"}` {
			t.Fatal(msg)
		}
	default:
		t.Fatal("操作側へ画面を利用できない理由を返さなかった")
	}
}

func TestStoppedDuringConsent(t *testing.T) {
	client := New("https://example.org/")
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	client.active = &connection{host: true, nonce: "current", notify: func(string, string) {}, cancel: cancel}
	client.CanShare = func() bool {
		client.SetPaused(true)

		return true
	}
	client.Start = func(string, func(string)) { t.Fatal("画面の確認中に停止した受付を使った") }
	client.Begin("current")
}
