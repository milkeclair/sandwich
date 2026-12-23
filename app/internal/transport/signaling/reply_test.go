package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func replySocket(ctx context.Context, t *testing.T) (*websocket.Conn, <-chan string) {
	t.Helper()
	received := make(chan string, 1)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		socket, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}

		defer func() { _ = socket.CloseNow() }()

		_, payload, err := socket.Read(ctx)
		if err == nil {
			received <- string(payload)
		}
	}))
	t.Cleanup(srv.Close)

	socket, response, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(srv.URL, "https"), &websocket.DialOptions{HTTPClient: srv.Client()})
	if err != nil {
		if response != nil {
			_ = response.Body.Close()
		}

		t.Fatal(err)
	}

	t.Cleanup(func() { _ = socket.CloseNow() })

	return socket, received
}

func TestRDPReply(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket, received := replySocket(ctx, t)
	desktop := desktopLink(t)
	owner := Owner{Nonce: strings.Repeat("b", 36)}
	link := &connection{nonce: strings.Repeat("a", 36), cancel: cancel, notify: func(string, string) {}}
	client := &Client{active: link}
	defer client.Close()
	client.AnswerRDP = func(_ context.Context, desc authentication.Description) (*peer.Link, authentication.Description, error) {
		if desc.Local != owner.Nonce || desc.Remote != link.nonce || desc.Signature != "proof" {
			t.Fatal("今回の両端の情報がありません")
		}

		return desktop, authentication.Description{Type: "answer", SDP: "reply", Signature: "signed"}, nil
	}
	start := make(chan bool, 1)
	client.ViewRDP = func(local string, got *peer.Link) { start <- got == desktop && client.WatchViewer(local, cancel) }

	if msg, failure := owner.receive(ctx, client, packet{link: link, socket: socket, flow: pendingOffer(t, recoveryOffer), payload: []byte(recoveryOffer)}); msg != "" || failure != "" {
		t.Fatal("復旧用の応答を送れません", failure)
	}

	checkReply(t, awaitReply(ctx, t, received))

	if !awaitReply(ctx, t, start) {
		t.Fatal("期限設定後に同じ接続を渡せません")
	}
}

func TestClosedRDP(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	socket, _ := replySocket(ctx, t)
	if err := socket.CloseNow(); err != nil {
		t.Fatal(err)
	}

	desktop := desktopLink(t)
	link := &connection{cancel: cancel}
	client := &Client{active: link}
	defer client.Close()
	client.AnswerRDP = func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		return desktop, authentication.Description{Type: "answer", SDP: "reply", Signature: "signed"}, nil
	}
	client.ViewRDP = func(string, *peer.Link) { t.Error("送信に失敗した応答で画面を開始しました") }
	var owner Owner

	_, failure := owner.receive(ctx, client, packet{link: link, socket: socket, flow: pendingOffer(t, recoveryOffer), payload: []byte(recoveryOffer)})
	if failure != "failed" || client.viewing != nil {
		t.Fatal("応答を送信できないまま操作を開始しました", failure)
	}
}

func awaitReply[T any](ctx context.Context, t *testing.T, reply <-chan T) T {
	t.Helper()

	select {
	case value := <-reply:
		return value
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}

	var empty T

	return empty
}

func checkReply(t *testing.T, raw string) {
	t.Helper()
	var reply authentication.Description

	if json.Unmarshal([]byte(raw), &reply) != nil || reply.Type != "answer" || reply.SDP != "reply" || reply.Signature != "signed" {
		t.Fatal("署名済み応答が届きません")
	}
}
