package signaling

import (
	"context"
	"testing"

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
	_, reason := app.incoming(t.Context(), link, nil, nil, []byte(`{"type":"request","device":{"id":"same","key":"key"},"binding":"new"}`))
	if reason != "mismatch" {
		t.Fatal(reason)
	}
}

func TestHostKeyFromUI(t *testing.T) {
	app := New("https://example.org/")
	link := &connection{id: "12345678-1234-4234-9234-123456789012", host: true, out: make(chan string, 1)}
	app.active = link
	app.Handle(`{"Action":"send","ID":"12345678-1234-4234-9234-123456789012","Data":"{\"type\":\"hostKey\"}"}`, nil, nil)
	if len(link.out) != 0 {
		t.Fatal("画面から受信側の照合応答を送れた")
	}
}

func TestRejectFromUI(t *testing.T) {
	app := New("https://example.org/")
	link := &connection{id: "12345678-1234-4234-9234-123456789012", host: true, out: make(chan string, 1)}
	app.active = link
	app.Handle(`{"Action":"send","ID":"12345678-1234-4234-9234-123456789012","Data":"{\"type\":\"reject\"}"}`, nil, nil)
	if len(link.out) != 1 {
		t.Fatal("画面から着信を拒否できない")
	}
}
