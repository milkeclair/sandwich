package signaling

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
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

const recoveryOffer = `{"type":"offer","sdp":"v=0\r\na=sandwich-rdp\r\nm=application 9\r\n","signature":"proof"}`

func TestNormalOffer(t *testing.T) {
	var owner Owner
	const raw = `{"type":"offer","sdp":"v=0\r\n"}`

	msg, failure := owner.receive(t.Context(), &Client{}, &connection{}, nil, nil, []byte(raw))
	if failure != "" || msg != raw {
		t.Fatal("通常の要求が画面に届きません")
	}
}

func TestUnsupportedRDP(t *testing.T) {
	var owner Owner

	msg, failure := owner.receive(t.Context(), &Client{}, &connection{}, nil, nil, []byte(recoveryOffer))
	if failure != "unsupported" || msg != "" {
		t.Fatal("未対応の復旧要求が通常の画面に届きました")
	}
}

func TestInvalidRDP(t *testing.T) {
	var owner Owner
	client := &Client{}
	client.AnswerRDP = func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		return nil, authentication.Description{}, pairing.ErrKey
	}
	client.ViewRDP = func(string, *peer.Link) { t.Error("署名の照合に失敗しても操作が始まりました") }

	msg, failure := owner.receive(t.Context(), client, &connection{}, nil, nil, []byte(recoveryOffer))
	if failure != "invalid" || msg != "" {
		t.Fatal("署名の照合に失敗した要求を通常共有へ渡しました")
	}
}

func pendingOffer(t *testing.T, raw string) *session.Exchange {
	t.Helper()

	flow := session.New(false)
	if !flow.Receive([]byte(`{"type":"challenge"}`)) || !flow.Send(`{"type":"proof"}`) ||
		!flow.Receive([]byte(`{"type":"owner"}`)) || !flow.Receive([]byte(`{"type":"hostKey"}`)) ||
		!flow.Send(`{"type":"viewerKey"}`) || !flow.Send(`{"type":"checked"}`) || !flow.Receive([]byte(raw)) {
		t.Fatal("要求を受け取れません")
	}

	return flow
}

func desktopLink(t *testing.T) *peer.Link {
	t.Helper()

	return checkedLink(t, func(context.Context, pairing.Device) (bool, error) { return true, nil })
}

func checkedLink(t *testing.T, allowed func(context.Context, pairing.Device) (bool, error)) *peer.Link {
	t.Helper()

	return purposeLink(t, authentication.RDP, allowed)
}

func purposeLink(t *testing.T, purpose authentication.Purpose, allowed func(context.Context, pairing.Device) (bool, error)) *peer.Link {
	t.Helper()

	local, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	remote, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	target := pairing.FromKey(remote)
	target.Binding = strings.Repeat("c", 64)

	desktop, err := peer.NewLink(t.Context(), peer.Recovery{
		Purpose: purpose, Origin: "https://example.org/", Local: strings.Repeat("a", 36), Remote: strings.Repeat("b", 36),
		Self: pairing.FromKey(local), Target: target, Allowed: allowed,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(desktop.Close)

	return desktop
}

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

	msg, failure := owner.receive(ctx, client, link, socket, pendingOffer(t, recoveryOffer), []byte(recoveryOffer))
	if msg != "" || failure != "" {
		t.Fatal("復旧用の応答を送れません", failure)
	}

	select {
	case raw := <-received:
		var reply authentication.Description
		if json.Unmarshal([]byte(raw), &reply) != nil || reply.Type != "answer" || reply.SDP != "reply" || reply.Signature != "signed" {
			t.Fatal("署名済み応答が届きません")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}

	select {
	case ok := <-start:
		if !ok {
			t.Fatal("期限設定後に同じ接続を渡せません")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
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

	_, failure := owner.receive(ctx, client, link, socket, pendingOffer(t, recoveryOffer), []byte(recoveryOffer))
	if failure != "failed" || client.viewing != nil {
		t.Fatal("応答を送信できないまま操作を開始しました", failure)
	}
}
