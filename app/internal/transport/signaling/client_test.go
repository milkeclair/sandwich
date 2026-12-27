package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRoute(t *testing.T) {
	if route.MatchString("/v2/host/ABCD-EFGH-JKMN?redirect=evil") {
		t.Fatal("クエリ付きの経路を受理")
	}
}

func TestInvalidLogin(t *testing.T) {
	if _, err := authorize(t.Context(), "http://localhost/", nil); err == nil {
		t.Fatal("平文の認証を許可")
	}
}

func connect(t *testing.T, h http.HandlerFunc) <-chan event {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.SignHost = testSignature
	client.transport = srv.Client().Transport
	client.login = func(context.Context, string, func(string) error) (loginResult, error) {
		return loginResult{token: "mock-secret", record: "mock-secret"}, nil
	}
	events := make(chan event, 8)
	client.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/host/ABCD-EFGH-JKMN"}`, Window{Reply: func(raw string) {
		var e event
		if strings.Contains(raw, "mock-secret") || json.Unmarshal([]byte(raw), &e) != nil {
			t.Error("不正なイベント")
		}

		events <- e
	}})

	return events
}

func next(t *testing.T, events <-chan event) event {
	t.Helper()

	select {
	case e := <-events:
		return e
	case <-time.After(5 * time.Second):
		t.Fatal("応答なし")

		return event{}
	}
}

func TestAccess(t *testing.T) {
	events := connect(t, func(writer http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "Bearer mock-secret" || req.Header.Get("Origin") != "https://"+req.Host {
			writer.WriteHeader(http.StatusForbidden)

			return
		}

		interrupt(writer, req)
	})
	for {
		reply := next(t, events)
		if reply.Kind == "close" {
			t.Fatal("受信前に切断")
		}

		if reply.Kind == "message" {
			var msg challenge
			if json.Unmarshal([]byte(reply.Data), &msg) != nil || msg.Type != "ready" || msg.Nonce == "" || msg.Version != "test" {
				t.Fatal(reply)
			}

			return
		}
	}
}

func TestRedirect(t *testing.T) {
	events := connect(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/other" {
			t.Error("リダイレクトに追従")

			return
		}

		http.Redirect(writer, request, "/other", http.StatusFound)
	})
	for {
		e := next(t, events)
		if e.Kind == "close" {
			if e.Data != "denied" {
				t.Fatal(e)
			}

			return
		}
	}
}

func TestOfflineReuse(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.transport = srv.Client().Transport
	client.login = func(context.Context, string, func(string) error) (loginResult, error) {
		return loginResult{token: "mock", record: "mock"}, nil
	}
	events := make(chan event, 8)
	reply := func(raw string) {
		var e event
		if json.Unmarshal([]byte(raw), &e) != nil {
			t.Error("不正なイベント")
		}

		events <- e
	}
	const request = `{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/viewer/ABCD-EFGH-JKMN"}`
	client.Handle(request, Window{Reply: reply})

	if next(t, events).Kind != "login" || next(t, events).Data != "unavailable" {
		t.Fatal("初回の認証か接続先の確認に失敗")
	}

	client.Handle(request, Window{Reply: reply})

	if next(t, events).Data != "unavailable" {
		t.Fatal("接続先が不在のために本人確認が再発")
	}
}

func TestBusyDuringLogin(t *testing.T) {
	client := Client{active: &connection{}}
	if !client.Busy() {
		t.Fatal("本人確認中に仲介先を変更できる")
	}
}
