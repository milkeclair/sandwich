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

func startupServer(attempts *atomic.Int32, request chan<- string) *httptest.Server {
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

		name, err := registrationName(ctx, socket)
		if err != nil {
			return
		}

		_ = socket.Write(ctx, websocket.MessageText, []byte(`{"type":"ready"}`))

		_ = socket.Write(ctx, websocket.MessageText, []byte(`{"type":"request"}`))
		if _, _, err := socket.Read(ctx); err != nil {
			return
		}

		request <- name
		_, _, _ = socket.Read(ctx)
	}))
}

func TestStartupAttach(t *testing.T) {
	fixture := startupClient(t)
	app := fixture.client
	app.Listen(t.Context())

	select {
	case <-fixture.request:
	case <-time.After(5 * time.Second):
		t.Fatal("画面起動前に受付が始まらない")
	}

	events := make(chan event, 8)
	const windowID = "12345678-1234-4234-9234-123456789012"
	app.Handle(`{"Action":"connect","ID":"`+windowID+`","Path":"/v2/host/`+fixture.device.ID+`"}`, Window{Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil || msg.ID != windowID {
			t.Error("画面の接続IDに対応しない通知")
		}

		events <- msg
	}})

	if next(t, events).Kind != "open" {
		t.Fatal("接続通知がない")
	}

	var ready challenge
	if json.Unmarshal([]byte(next(t, events).Data), &ready) != nil || ready.Type != "ready" {
		t.Fatal("受付完了通知がない")
	}

	if next(t, events).Data != `{"type":"request"}` || fixture.attempts.Load() != 1 {
		t.Fatal("最初の受付で着信を引き継げない")
	}

	app.Handle(`{"Action":"close","ID":"`+windowID+`"}`, Window{})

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

type startupFixture struct {
	client   *Client
	device   pairing.Device
	attempts *atomic.Int32
	request  <-chan string
}

func startupClient(t *testing.T) startupFixture {
	t.Helper()

	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := pairing.FromKey(public)
	attempts := new(atomic.Int32)
	request := make(chan string, 1)
	server := startupServer(attempts, request)
	t.Cleanup(server.Close)
	app := New(server.URL + "/")
	t.Cleanup(app.Close)
	app.transport = server.Client().Transport
	app.Receiver = func(context.Context) (*Receiver, error) {
		return &Receiver{Device: device, Sign: func(context.Context, string) (string, error) { return "signed", nil }}, nil
	}
	app.SignHost = testSignature
	app.Inspect = inspectTest

	return startupFixture{client: app, device: device, attempts: attempts, request: request}
}
