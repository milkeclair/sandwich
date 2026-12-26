package signaling

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

func recoveryHost(t *testing.T) (*Client, *connection) {
	t.Helper()
	client, link := pendingHost(t, func() {})
	link.receiver = &Receiver{}
	client.Recovery = &Recovery{
		Offer: func(context.Context, string) (*peer.Link, authentication.Description, error) {
			return nil, authentication.Description{}, pairing.ErrKey
		},
		Serve: func(context.Context, *peer.Link) { t.Error("照合前に復旧しました") },
	}

	return client, link
}

func TestRecoveryStartup(t *testing.T) {
	client, link := recoveryHost(t)
	if !client.canRecover(link, client.Recovery) {
		t.Fatal("端末登録による受付で復旧できません")
	}
}

func TestRecoveryLogin(t *testing.T) {
	client, link := recoveryHost(t)

	link.receiver = nil
	if client.canRecover(link, client.Recovery) {
		t.Fatal("通常の本人認証で復旧を許可しました")
	}
}

func TestRecoverySharing(t *testing.T) {
	client, link := recoveryHost(t)

	client.Start = func(string, func(string)) {}
	if client.canRecover(link, client.Recovery) {
		t.Fatal("通常の画面共有と混在しています")
	}
}

func TestRecoveryManual(t *testing.T) {
	client, _ := recoveryHost(t)
	if client.unavailable("viewerKey", availability{}) != "approval_required" {
		t.Fatal("手動許可の端末を拒否できません")
	}
}

func TestRecoveryStopped(t *testing.T) {
	client, link := recoveryHost(t)
	client.SetPaused(true)

	if client.canRecover(link, client.Recovery) {
		t.Fatal("受信停止後も復旧できます")
	}
}

func recoverySocket(t *testing.T, handle func(*websocket.Conn)) *websocket.Conn {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}

		defer func() { _ = conn.CloseNow() }()
		handle(conn)
	}))
	t.Cleanup(srv.Close)

	socket, response, err := websocket.Dial(t.Context(), "wss"+strings.TrimPrefix(srv.URL, "https"), &websocket.DialOptions{HTTPClient: srv.Client()})
	if err != nil {
		if response != nil {
			_ = response.Body.Close()
		}

		t.Fatal(err)
	}

	t.Cleanup(func() { _ = socket.CloseNow() })

	return socket
}

func hostFlow(t *testing.T) *session.Exchange {
	t.Helper()

	flow := session.New(true)
	if !flow.Receive([]byte(`{"type":"challenge"}`)) || !flow.Send(`{"type":"proof"}`) ||
		!flow.Receive([]byte(`{"type":"ready"}`)) || !flow.Receive([]byte(`{"type":"request"}`)) ||
		!flow.Send(`{"type":"hostKey"}`) || !flow.Receive([]byte(`{"type":"viewerKey"}`)) ||
		!flow.Receive([]byte(`{"type":"checked"}`)) {
		t.Fatal("着信の照合失敗")
	}

	return flow
}

func TestRecoveryInvalidAnswer(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket := recoverySocket(t, func(conn *websocket.Conn) {
		if _, _, err := conn.Read(ctx); err != nil {
			return
		}

		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"answer","sdp":"invalid"}`))
		_, _, _ = conn.Read(ctx)
	})
	desktop := desktopLink(t)
	client, _ := recoveryHost(t)

	client.Recovery.Offer = func(_ context.Context, local string) (*peer.Link, authentication.Description, error) {
		return desktop, authentication.Description{Type: "offer", Local: local, SDP: "v=0\r\na=sandwich-rdp\r\nm=application 9\r\n", Signature: "test"}, nil
	}
	if reason := client.Recovery.receive(ctx, recoveryRequest{local: "local", socket: socket, flow: hostFlow(t)}); reason != "invalid" {
		t.Fatal(reason)
	}
}

func TestRecoveryRevoked(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	flow := hostFlow(t)
	if !flow.Send(recoveryOffer) || !flow.Receive([]byte(`{"type":"answer"}`)) {
		t.Fatal("応答を確認できません")
	}

	started := make(chan struct{})
	socket := recoverySocket(t, func(conn *websocket.Conn) {
		select {
		case <-started:
		case <-ctx.Done():
			return
		}

		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"lease"}`))
		_ = conn.Close(websocket.StatusNormalClosure, "viewer_revoked")
	})
	stopped := false

	recovery := Recovery{Serve: func(run context.Context, _ *peer.Link) {
		close(started)
		<-run.Done()
		stopped = true
	}}
	if reason := recovery.serve(ctx, desktopLink(t), leaseStream{socket: socket, flow: flow}); reason != "viewer_revoked" || !stopped {
		t.Fatal("失効後に復旧が残りました", reason)
	}
}

func TestRecoveryDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	socket := recoverySocket(t, func(conn *websocket.Conn) { _, _, _ = conn.Read(ctx) })
	if _, reason := (leaseStream{socket: socket, flow: hostFlow(t)}).read(ctx, time.Millisecond); reason != "failed" || ctx.Err() != nil {
		t.Fatal("応答期限で待機を終了できません", reason)
	}
}

func TestRecoveryCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket := recoverySocket(t, func(conn *websocket.Conn) { _, _, _ = conn.Read(ctx) })
	run, stop := context.WithCancel(ctx)
	defer stop()
	stopped := false
	recovery := Recovery{Serve: func(active context.Context, _ *peer.Link) {
		stop()
		<-active.Done()
		stopped = true
	}}
	recovery.serve(run, desktopLink(t), leaseStream{socket: socket, flow: hostFlow(t)})

	if !stopped || ctx.Err() != nil {
		t.Fatal("受信停止後も通信が残りました")
	}
}
