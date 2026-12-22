package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func interrupt(w http.ResponseWriter, req *http.Request) {
	socket, err := websocket.Accept(w, req, nil)
	if err != nil {
		return
	}

	defer func() { _ = socket.CloseNow() }()
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	if socket.Write(ctx, websocket.MessageText, []byte(hostChallenge)) != nil {
		return
	}

	if _, _, err = socket.Read(ctx); err != nil {
		return
	}

	_ = socket.Write(ctx, websocket.MessageText, []byte(`{"type":"ready"}`))
}

func TestResume(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(interrupt))
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.transport = srv.Client().Transport
	client.SignHost = testSignature
	client.credential = "local"
	events := make(chan event, 16)
	link := &connection{host: true, id: "12345678-1234-1234-1234-123456789012", out: make(chan string, queueSize)}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	link.cancel = cancel
	go client.run(ctx, opening{link: link, path: "/v2/host/ABCD-EFGH-JKMN", key: client.credential, Open: nil, Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			msg.Kind = "invalid"
		}

		events <- msg
	}})
	wait := func(kind string) string {
		t.Helper()

		msg := next(t, events)
		if msg.Kind != kind {
			t.Fatalf("受信 %v 期待 %s", msg, kind)
		}

		return msg.Data
	}
	ready := func() string {
		t.Helper()
		wait("open")

		var msg challenge
		if json.Unmarshal([]byte(wait("message")), &msg) != nil || msg.Type != "ready" || msg.Nonce == "" {
			t.Fatal("受付未完了")
		}

		return msg.Nonce
	}
	first := ready()

	if wait("retry") != "1" {
		t.Fatal("初回の再試行間隔が不正")
	}

	if ready() == first {
		t.Fatal("前回の識別子を再利用")
	}
}

func TestRenewAfterResume(t *testing.T) {
	var first sync.Once
	srv := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		accepted := false
		first.Do(func() { accepted = true })

		if accepted {
			interrupt(writer, req)
		} else {
			http.Redirect(writer, req, "https://team.cloudflareaccess.com/cdn-cgi/access/login/127.0.0.1", http.StatusFound)
		}
	}))
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.transport = srv.Client().Transport
	client.SignHost = testSignature
	client.login = func(context.Context, string, func(string) error) (string, error) {
		return ticket, nil
	}
	events := make(chan event, 16)
	client.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/host/ABCD-EFGH-JKMN"}`, Window{Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			msg.Kind = "invalid"
		}

		events <- msg
	}})
	wait := func(kind string) {
		t.Helper()

		if msg := next(t, events); msg.Kind != kind {
			t.Fatalf("受信 %v 期待 %s", msg, kind)
		}
	}
	wait("login")
	wait("open")
	wait("message")
	wait("retry")
	wait("login")
	// 更新直後にもログインを要求されたら、ブラウザを開き続けず終了する。
	wait("close")
}

func TestHostConflict(t *testing.T) {
	var first sync.Once

	events := connect(t, func(writer http.ResponseWriter, req *http.Request) {
		conflict := false
		first.Do(func() { conflict = true })

		if conflict {
			writer.WriteHeader(http.StatusConflict)
		} else {
			interrupt(writer, req)
		}
	})
	for {
		msg := next(t, events)
		switch msg.Kind {
		case "open":
			return
		case "close":
			t.Fatalf("前の受付が終了した後に再試行できない: %v", msg)
		}
	}
}

func TestViewerConflict(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusConflict)
	}))
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.transport = srv.Client().Transport
	client.credential = ticket
	events := make(chan event, 8)
	client.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/viewer/ABCD-EFGH-JKMN"}`, Window{Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Error("応答を読み取れない")
		}

		events <- msg
	}})

	if msg := next(t, events); msg.Kind != "close" || msg.Data != "busy" {
		t.Fatalf("使用中の端末への発信が終了しない: %v", msg)
	}
}
