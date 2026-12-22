package signaling

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func startupServer(attempts *atomic.Int32, request chan<- struct{}) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodPost {
			attempts.Add(1)
			_, _ = writer.Write([]byte(hostChallenge))

			return
		}

		socket, err := websocket.Accept(writer, req, nil)
		if err != nil {
			return
		}

		defer func() { _ = socket.CloseNow() }()
		ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
		defer cancel()

		_ = socket.Write(ctx, websocket.MessageText, []byte(hostChallenge))
		if _, _, err := socket.Read(ctx); err != nil {
			return
		}

		_ = socket.Write(ctx, websocket.MessageText, []byte(`{"type":"ready"}`))

		_ = socket.Write(ctx, websocket.MessageText, []byte(`{"type":"request"}`))
		if _, _, err := socket.Read(ctx); err != nil {
			return
		}

		request <- struct{}{}
		_, _, _ = socket.Read(ctx)
	}))
}

func TestStartupAttach(t *testing.T) {
	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := pairing.FromKey(public)
	var attempts atomic.Int32
	request := make(chan struct{}, 1)
	server := startupServer(&attempts, request)
	defer server.Close()
	app := New(server.URL + "/")
	defer app.Close()
	app.transport = server.Client().Transport
	app.Receiver = func(context.Context) (*Receiver, error) {
		return &Receiver{Device: device, Sign: func(context.Context, string) (string, error) { return "signed", nil }}, nil
	}
	app.SignHost = testSignature
	app.Inspect = inspectTest
	app.Listen(t.Context())

	select {
	case <-request:
	case <-time.After(5 * time.Second):
		t.Fatal("画面起動前に受付が始まらない")
	}

	events := make(chan event, 8)
	const windowID = "12345678-1234-4234-9234-123456789012"
	app.Handle(`{"Action":"connect","ID":"`+windowID+`","Path":"/v2/host/`+device.ID+`"}`, nil, func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil || msg.ID != windowID {
			t.Error("画面の接続IDに対応しない通知")
		}

		events <- msg
	})

	if next(t, events).Kind != "open" {
		t.Fatal("接続通知がない")
	}

	var ready challenge
	if json.Unmarshal([]byte(next(t, events).Data), &ready) != nil || ready.Type != "ready" {
		t.Fatal("受付完了通知がない")
	}

	if next(t, events).Data != `{"type":"request"}` || attempts.Load() != 1 {
		t.Fatal("最初の受付で着信を引き継げない")
	}

	app.Handle(`{"Action":"close","ID":"`+windowID+`"}`, nil, nil)

	if app.Busy() {
		t.Fatal("画面から受付を停止できない")
	}
}

func TestStartupStop(t *testing.T) {
	app := New("https://sandwich.example/")
	defer app.Close()
	started := make(chan struct{})
	stopped := make(chan struct{})
	app.Receiver = func(ctx context.Context) (*Receiver, error) {
		close(started)
		<-ctx.Done()
		close(stopped)

		return nil, ctx.Err()
	}
	app.Listen(t.Context())
	<-started
	app.SetPaused(true)

	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("受信停止後に登録確認が残った")
	}
}

func TestStartupExpiry(t *testing.T) {
	start := &startup{}
	start.notify("message", `{"type":"ready"}`)
	start.notify("message", `{"type":"request"}`)
	start.notify("close", "revoked")
	var received []event
	start.attach("view", func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Fatal("通知を解析できない")
		}

		received = append(received, msg)
	})

	if len(received) != 1 || received[0].Data != "revoked" {
		t.Fatal("登録失効後に過去の着信が届いた")
	}
}

func TestStartupUnregistered(t *testing.T) {
	app := New("https://sandwich.example/")
	defer app.Close()
	app.Receiver = func(context.Context) (*Receiver, error) { return nil, nil }
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	app.startup = &startup{cancel: cancel}
	app.listen(ctx, app.startup, 0)

	if app.Busy() || ctx.Err() == nil {
		t.Fatal("受信登録がないのに接続を開始した")
	}
}

func TestStartupClose(t *testing.T) {
	app := New("https://sandwich.example/")
	requested := make(chan struct{})
	done := make(chan struct{})
	app.Receiver = func(ctx context.Context) (*Receiver, error) {
		close(requested)
		<-ctx.Done()
		close(done)

		return nil, ctx.Err()
	}
	app.Listen(t.Context())

	select {
	case <-requested:
	case <-time.After(time.Second):
		t.Fatal("受信登録を確認できない")
	}

	app.Close()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("終了後も登録確認が残った")
	}
}

func TestStartupRetry(t *testing.T) {
	start := &startup{}
	start.notify("open", "")
	start.notify("message", `{"type":"ready"}`)
	start.notify("retry", "1")
	var received []event
	start.attach("view", func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Fatal("通知を解析できない")
		}

		received = append(received, msg)
	})

	if len(received) != 1 || received[0].Kind != "retry" {
		t.Fatal("再接続の待機中に古い受付状態が届いた")
	}
}

func TestStartupTimeout(t *testing.T) {
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	app := New("https://sandwich.example/")
	app.startup = &startup{cancel: cancel}
	app.active = &connection{startup: app.startup, cancel: cancel, host: true}
	app.startup.notify("message", `{"type":"request"}`)
	app.finish(app.active, "timeout", func(string, string) { t.Fatal("期限切れの着信を画面に渡した") })

	if app.startup != nil {
		t.Fatal("次の受付に古い要求が残った")
	}
}
