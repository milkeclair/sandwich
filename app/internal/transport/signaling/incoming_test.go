package signaling

import (
	"context"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestUnexpectedViewer(t *testing.T) {
	app := New("https://example.org/")
	app.Inspect = func(context.Context, string, Incoming) (authentication.Proof, Decision, error) {
		t.Fatal("再接続を待っていた相手以外と照合を開始した")

		return authentication.Proof{}, Decision{}, ErrAccess
	}
	link := &connection{expected: &pairing.Device{ID: "same", Key: "key", Binding: "previous"}}

	_, reason := app.incoming(t.Context(), packet{link: link, socket: nil, flow: nil, payload: []byte(`{"type":"request","device":{"id":"same","key":"key"},"binding":"new"}`)})
	if reason != "mismatch" {
		t.Fatal(reason)
	}
}

func TestUIHostKey(t *testing.T) {
	app := New("https://example.org/")
	link := &connection{id: "12345678-1234-4234-9234-123456789012", host: true, out: make(chan string, 1)}
	app.active = link
	app.Handle(`{"Action":"send","ID":"12345678-1234-4234-9234-123456789012","Data":"{\"type\":\"hostKey\"}"}`, Window{})

	if len(link.out) != 0 {
		t.Fatal("画面から受信側の照合応答を送れた")
	}
}

func TestRejectFromUI(t *testing.T) {
	app := New("https://example.org/")
	link := &connection{id: "12345678-1234-4234-9234-123456789012", host: true, out: make(chan string, 1)}
	app.active = link
	app.Handle(`{"Action":"send","ID":"12345678-1234-4234-9234-123456789012","Data":"{\"type\":\"reject\"}"}`, Window{})

	if len(link.out) != 1 {
		t.Fatal("画面から着信を拒否できない")
	}
}

func TestAutomaticWithoutScreen(t *testing.T) {
	client := New("https://example.org/")
	client.CanApprove = func() bool {
		t.Fatal("自動許可の相手に現地での承認を要求した")

		return false
	}
	client.Inspect = func(context.Context, string, Incoming) (authentication.Proof, Decision, error) {
		return authentication.Proof{}, Decision{Automatic: true}, nil
	}

	_, reason := client.incoming(t.Context(), packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(`{"type":"viewerKey"}`)})
	if reason != "" {
		t.Fatal(reason)
	}
}

func TestUnsignedWithoutScreen(t *testing.T) {
	client := New("https://example.org/")
	client.CanApprove = func() bool {
		t.Fatal("署名検証に失敗した相手に対して画面状態を調べた")

		return false
	}
	client.Inspect = func(context.Context, string, Incoming) (authentication.Proof, Decision, error) {
		return authentication.Proof{}, Decision{}, ErrAccess
	}

	_, reason := client.incoming(t.Context(), packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(`{"type":"viewerKey"}`)})
	if reason != "invalid" {
		t.Fatal(reason)
	}
}

func TestApprovalRequiredRearms(t *testing.T) {
	client := New("https://example.org/")
	defer client.Close()
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	start := &startup{cancel: cancel, restart: func() { client.startListening(t.Context()) }}
	start.notify("message", `{"type":"request"}`)
	client.startup = start
	client.active = &connection{startup: start, cancel: cancel, host: true, request: deliveredRequest}
	restarted := make(chan struct{})
	client.Receiver = func(context.Context) (*Receiver, error) {
		close(restarted)

		return nil, nil
	}
	client.finish(client.active, ending{reason: "approval_required", notify: func(string, string) {
		t.Fatal("承認できない着信を起動中の画面に渡した")
	}})

	select {
	case <-restarted:
	case <-time.After(time.Second):
		t.Fatal("次の受付を開始しなかった")
	}
}

func TestLockedAfterCheck(t *testing.T) {
	client := New("https://example.org/")

	client.CanShare = func() bool { return false }
	if reason := client.unavailable("checked", availability{ready: true}); reason != "screen_unavailable" {
		t.Fatal("画面を使えない状態で共有を開始する", reason)
	}
}

func TestScreenBeforeConsent(t *testing.T) {
	client := New("https://example.org/")
	client.CanShare = func() bool {
		t.Fatal("許可前に端末の画面状態を確認した")

		return false
	}
	client.unavailable("checked", availability{})
}
