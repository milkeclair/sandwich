package signaling

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestLeaseNotice(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		socket, err := websocket.Accept(w, req, nil)
		if err != nil {
			return
		}
		defer func() { _ = socket.CloseNow() }()
		ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
		defer cancel()
		send := func(data string) { _ = socket.Write(ctx, websocket.MessageText, []byte(data)) }
		send(`{"type":"challenge"}`)
		if _, _, err = socket.Read(ctx); err != nil {
			return
		}
		send(`{"type":"ready"}`)
		send(`{"type":"request"}`)
		if _, _, err = socket.Read(ctx); err != nil {
			return
		}
		send(`{"type":"viewerKey"}`)
		send(`{"type":"checked"}`)
		if _, _, err = socket.Read(ctx); err != nil {
			return
		}
		send(`{"type":"answer"}`)
		send(`{ "type": "lease" }`)
	}))
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.transport = srv.Client().Transport
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	link := &connection{out: make(chan string, queueSize), cancel: cancel}
	client.active = link
	renewals := 0
	client.Registration = func(valid bool) {
		if valid {
			renewals++
		}
	}
	client.exchangeLoop(ctx, link, "/v2/host/ABCD-EFGH-JKMN", "local", nil, func(_ string, data string) {
		switch data {
		case `{"type":"challenge"}`:
			link.out <- `{"type":"proof"}`
		case `{"type":"request"}`:
			link.out <- `{"type":"hostKey"}`
		case `{"type":"checked"}`:
			link.out <- `{"type":"offer"}`
		}
	})
	if renewals != 1 {
		t.Fatalf("登録確認1回に対する期限延長は%d回", renewals)
	}
}
