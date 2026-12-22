package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func inspectTest(_ context.Context, _ string, _ Incoming) (authentication.Proof, Decision, error) {
	return authentication.Proof{}, Decision{}, nil
}

func TestLeaseNotice(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(leaseNotice))
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.SignHost = testSignature
	client.Inspect = inspectTest
	client.Answer = func(string, string) bool { return true }
	client.transport = srv.Client().Transport
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	link := &connection{host: true, out: make(chan string, queueSize), cancel: cancel}
	client.active = link
	renewals := 0
	client.Registration = func(valid bool) {
		if valid {
			renewals++
		}
	}
	client.exchangeLoop(ctx, negotiation{link: link, path: "/v2/host/ABCD-EFGH-JKMN", key: "local", open: nil, notify: func(_ string, payload string) {
		var msg challenge

		_ = json.Unmarshal([]byte(payload), &msg)
		switch msg.Type {
		case "lease":
			t.Error("登録確認が画面にも転送された")

		case "checked":
			link.out <- `{"type":"offer"}`
		}
	}})

	if renewals != 1 {
		t.Fatalf("登録確認1回に対する期限延長は%d回", renewals)
	}
}

func TestAnswerDeadline(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(answerDeadline))
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.Reveal = func(context.Context, Verification) (authentication.Proof, Decision, error) {
		return authentication.Proof{}, Decision{}, nil
	}
	client.transport = srv.Client().Transport
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	link := &connection{out: make(chan string, queueSize), cancel: cancel}
	client.active = link
	client.exchangeLoop(ctx, negotiation{link: link, path: "/v2/viewer/ABCD-EFGH-JKMN", key: "local", open: nil, notify: func(_ string, payload string) {
		var msg challenge

		_ = json.Unmarshal([]byte(payload), &msg)
		switch msg.Type {
		case "challenge":
			link.out <- `{"type":"proof"}`
		case "hostKey":
			link.out <- `{"type":"checked"}`
		case "offer":
			link.out <- `{"type":"answer"}`
		}
	}})
	client.mu.Lock()
	defer client.mu.Unlock()

	if client.viewing != link || link.lease == nil {
		t.Fatal("操作側の応答後、最初の登録確認を待つ期限がない")
	}
}

func leaseNotice(w http.ResponseWriter, req *http.Request) {
	socket, err := websocket.Accept(w, req, nil)
	if err != nil {
		return
	}

	defer func() { _ = socket.CloseNow() }()
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	leaseNoticeFlow(ctx, socket)
}

func leaseNoticeFlow(ctx context.Context, socket *websocket.Conn) {
	send := func(payload string) { _ = socket.Write(ctx, websocket.MessageText, []byte(payload)) }
	send(hostChallenge)

	if _, _, err := socket.Read(ctx); err != nil {
		return
	}

	send(`{"type":"ready"}`)
	send(`{"type":"request"}`)

	if _, _, err := socket.Read(ctx); err != nil {
		return
	}

	send(`{"type":"viewerKey"}`)
	send(`{"type":"checked"}`)

	if _, _, err := socket.Read(ctx); err != nil {
		return
	}

	send(`{"type":"answer"}`)
	send(`{ "type": "lease" }`)
}

func answerDeadline(w http.ResponseWriter, req *http.Request) {
	socket, err := websocket.Accept(w, req, nil)
	if err != nil {
		return
	}

	defer func() { _ = socket.CloseNow() }()
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	answerDeadlineFlow(ctx, socket)
}

func answerDeadlineFlow(ctx context.Context, socket *websocket.Conn) {
	send := func(payload string) { _ = socket.Write(ctx, websocket.MessageText, []byte(payload)) }
	send(`{"type":"challenge"}`)

	if _, _, err := socket.Read(ctx); err != nil {
		return
	}

	send(`{"type":"owner","binding":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","nonce":"remote"}`)
	send(`{"type":"hostKey"}`)

	if _, _, err := socket.Read(ctx); err != nil {
		return
	}

	if _, _, err := socket.Read(ctx); err != nil {
		return
	}

	send(`{"type":"offer"}`)

	if _, _, err := socket.Read(ctx); err != nil {
		return
	}
}
