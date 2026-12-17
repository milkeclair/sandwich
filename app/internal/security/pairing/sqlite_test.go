package pairing

import (
	"errors"
	"github.com/milkeclair/sandwich/app/internal/db"
	"path/filepath"
	"testing"
)

func open(t *testing.T, path string) Store {
	t.Helper()
	conn, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return Store{conn}
}

var sample = Device{"123456789", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}

func TestRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "端末.db")
	store := open(t, path)
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}
	store.DB.Close()
	saved, err := open(t, path).List(t.Context())
	if err != nil || len(saved) != 1 || saved[0] != sample {
		t.Fatal(saved, err)
	}
}
func TestReplacement(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}
	other := sample
	other.Key = "BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if !errors.Is(store.Register(t.Context(), other), ErrKey) {
		t.Fatal("鍵が上書きされた")
	}
}
func TestRevoke(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}
	if err := store.Revoke(t.Context(), sample); err != nil {
		t.Fatal(err)
	}
	ok, err := store.Known(t.Context(), sample)
	if ok || err != nil {
		t.Fatal(ok, err)
	}
}
