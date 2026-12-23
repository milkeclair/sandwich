package signaling

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

const hostChallenge = `{"type":"challenge","lease":true,"nonce":"12345678-1234-4234-9234-123456789012","version":"test"}`

func testSignature(context.Context, string, string) (string, string, error) {
	return "public", "signature", nil
}

func TestHostUnsupported(t *testing.T) {
	events := connect(t, func(w http.ResponseWriter, req *http.Request) {
		socket, err := websocket.Accept(w, req, nil)
		if err != nil {
			return
		}

		defer func() { _ = socket.CloseNow() }()

		_ = socket.Write(req.Context(), websocket.MessageText, []byte(`{"type":"challenge"}`))
		if _, _, err = socket.Read(req.Context()); err == nil {
			t.Error("登録確認が無効でも署名を送信")
		}
	})
	for {
		msg := next(t, events)
		if msg.Kind == "close" {
			if msg.Data != "unsupported" {
				t.Fatal(msg)
			}

			return
		}
	}
}

func TestCancelSignature(t *testing.T) {
	received := make(chan bool, 1)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		socket, err := websocket.Accept(w, req, nil)
		if err != nil {
			return
		}

		defer func() { _ = socket.CloseNow() }()
		_ = socket.Write(req.Context(), websocket.MessageText, []byte(hostChallenge))
		_, _, err = socket.Read(req.Context())
		received <- err == nil
	}))
	defer server.Close()
	client := New(server.URL + "/")
	defer client.Close()
	client.transport = server.Client().Transport
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	signed := false
	client.SignHost = func(context.Context, string, string) (string, string, error) {
		signed = true
		cancel()

		return "public", "signature", nil
	}
	link := &connection{host: true, cancel: cancel}
	client.exchangeLoop(ctx, negotiation{link: link, path: "/v2/host/ABCD-EFGH-JKMN", key: "local", open: nil, notify: func(string, string) {}})

	if !signed {
		t.Fatal("署名要求を受け取れない")
	}

	select {
	case sent := <-received:
		if sent {
			t.Fatal("取り消した後に署名を送信")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("接続が残っている")
	}
}

func TestLateSignature(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()

	if got := signatureFailure(ctx, nil, "storage"); got != "failed" {
		t.Fatal("期限後の署名で再試行できない", got)
	}
}

func TestDeniedAtDeadline(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()

	if got := signatureFailure(ctx, ErrRegistration, "denied"); got != "denied" {
		t.Fatal("登録失効が期限切れ扱いになった", got)
	}
}

func TestCancelledSignature(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()

	if got := signatureFailure(ctx, nil, "storage"); got == "failed" || got == "" {
		t.Fatal("取り消した署名を送信または再試行できる", got)
	}
}
