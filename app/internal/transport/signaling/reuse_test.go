package signaling

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

type memory struct{ value string }

func (m *memory) Read() (string, error) { return m.value, nil }

func (m *memory) Write(value string) error { m.value = value; return nil }

const ticket = "header.eyJleHAiOjQxMDI0NDQ4MDB9.signature"

type loginTrial struct {
	server *httptest.Server
	store  Vault
}

func attempt(t *testing.T, trial loginTrial) <-chan event {
	t.Helper()
	app := WithVault(trial.server.URL+"/", trial.store)
	t.Cleanup(app.Close)
	app.transport = trial.server.Client().Transport
	app.login = func(context.Context, string, func(string) error) (loginResult, error) {
		return loginResult{token: ticket, record: ticket}, nil
	}
	events := make(chan event, 8)
	app.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/viewer/ABCD-EFGH-JKMN"}`, Window{Reply: func(raw string) {
		var e event
		if json.Unmarshal([]byte(raw), &e) != nil {
			t.Error("不正なイベント")
		}

		events <- e
	}})

	return events
}

func TestRestart(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	store := keystore.Tickets{Dir: t.TempDir(), Key: key}

	first := attempt(t, loginTrial{server: srv, store: store})
	if next(t, first).Kind != "login" || next(t, first).Data != "unavailable" {
		t.Fatal("初回失敗")
	}

	reopened := keystore.Tickets{Dir: store.Dir, Key: key}
	if next(t, attempt(t, loginTrial{server: srv, store: reopened})).Data != "unavailable" {
		t.Fatal("再起動後に再認証")
	}
}

func TestForbidden(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	t.Cleanup(srv.Close)
	store := &memory{ticket}

	events := attempt(t, loginTrial{server: srv, store: store})
	if next(t, events).Data != "denied" || store.value != ticket {
		t.Fatal("403で再認証または削除が発生")
	}
}

func TestExpiration(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	const past = "header.eyJleHAiOjF9.signature"

	store := &memory{past}
	if next(t, attempt(t, loginTrial{server: srv, store: store})).Data != "unavailable" || store.value != past {
		t.Fatal("端末の時計で期限を判定した")
	}
}

func TestAccessLogin(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") == "Bearer "+ticket {
			http.NotFound(writer, request)

			return
		}

		writer.Header().Set("WWW-Authenticate", "Bearer")
		writer.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	store := &memory{"previous"}

	events := attempt(t, loginTrial{server: srv, store: store})
	if next(t, events).Kind != "login" || next(t, events).Data != "unavailable" || store.value != ticket {
		t.Fatal("Accessの要求に従って本人確認を更新できない")
	}
}

func TestOtherRedirect(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://team.cloudflareaccess.com.example.org/cdn-cgi/access/login/127.0.0.1", http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	store := &memory{ticket}
	if next(t, attempt(t, loginTrial{server: srv, store: store})).Data != "denied" || store.value != ticket {
		t.Fatal("別ドメインへの転送で認証を変更した")
	}
}

func TestLogout(t *testing.T) {
	store := &memory{ticket}

	app := WithVault("https://example.org/", store)
	if err := app.Logout(); err != nil {
		t.Fatal(err)
	}

	if store.value != "" {
		t.Fatal("ログアウト後に認証情報が残存")
	}
}

func TestInterruptedLogin(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	store := &memory{ticket}
	app := WithVault(srv.URL+"/", store)
	t.Cleanup(app.Close)
	app.transport = srv.Client().Transport
	app.login = func(context.Context, string, func(string) error) (loginResult, error) {
		return loginResult{}, context.Canceled
	}
	events := make(chan event, 4)
	app.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/viewer/ABCD-EFGH-JKMN"}`, Window{Reply: func(raw string) {
		var msg event
		if err := json.Unmarshal([]byte(raw), &msg); err != nil {
			t.Error(err)
		}

		events <- msg
	}})

	if next(t, events).Kind != "login" || next(t, events).Kind != "close" || store.value != ticket {
		t.Fatal("本人確認の中断で保存済みの認証を失った")
	}
}
