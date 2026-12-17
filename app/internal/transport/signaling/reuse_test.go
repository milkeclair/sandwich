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

func (m *memory) Read() (string, error)    { return m.value, nil }
func (m *memory) Write(value string) error { m.value = value; return nil }

const ticket = "header.eyJleHAiOjQxMDI0NDQ4MDB9.signature"

func attempt(t *testing.T, srv *httptest.Server, store Vault) <-chan event {
	t.Helper()
	app := WithVault(srv.URL+"/", store)
	t.Cleanup(app.Close)
	app.transport = srv.Client().Transport
	app.login = func(context.Context, string, func(string) error) (string, error) { return ticket, nil }
	events := make(chan event, 8)
	app.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/viewer/123456789"}`, nil, func(raw string) {
		var e event
		if json.Unmarshal([]byte(raw), &e) != nil {
			t.Error("不正なイベント")
		}
		events <- e
	})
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
	first := attempt(t, srv, store)
	if next(t, first).Kind != "login" || next(t, first).Data != "unavailable" {
		t.Fatal("初回失敗")
	}
	reopened := keystore.Tickets{Dir: store.Dir, Key: key}
	if next(t, attempt(t, srv, reopened)).Data != "unavailable" {
		t.Fatal("再起動後に再認証")
	}
}

func TestRevoked(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	t.Cleanup(srv.Close)
	store := &memory{ticket}
	events := attempt(t, srv, store)
	if next(t, events).Kind != "login" || next(t, events).Kind != "close" || store.value != "" {
		t.Fatal("再認証は一回で停止し拒否された証明を削除する")
	}
}

func TestExpiration(t *testing.T) {
	if !expired("header.eyJleHAiOjF9.signature") {
		t.Fatal("期限切れ")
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
