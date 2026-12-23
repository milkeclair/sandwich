package keystore

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func saved(t *testing.T) Tickets {
	t.Helper()

	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	store := Tickets{Dir: t.TempDir(), Key: key}
	if err = store.Write("sample-access-credential"); err != nil {
		t.Fatal(err)
	}

	return store
}

func TestReopen(t *testing.T) {
	store := saved(t)

	reopened := Tickets{Dir: store.Dir, Key: store.Key}
	if got, err := reopened.Read(); err != nil || got != "sample-access-credential" {
		t.Fatal("読み込み失敗", err)
	}
}

func TestCiphertext(t *testing.T) {
	store := saved(t)

	raw, err := os.ReadFile(filepath.Join(store.Dir, ticketFile))
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Contains(raw, []byte("sample-access-credential")) {
		t.Fatal("平文を保存")
	}
}

func TestReplacement(t *testing.T) {
	store := saved(t)

	store.Key = saved(t).Key
	if _, err := store.Read(); err == nil {
		t.Fatal("別端末で復号")
	}
}

func TestLogout(t *testing.T) {
	store := saved(t)
	if err := store.Write(""); err != nil {
		t.Fatal(err)
	}

	if got, err := store.Read(); err != nil || got != "" {
		t.Fatal("削除失敗", err)
	}
}

func TestMissingTicketKey(t *testing.T) {
	store := saved(t)

	store.Key = nil
	if token, err := store.Read(); token != "" || !errors.Is(err, ErrLocked) {
		t.Fatal("保管鍵なしで認証情報を参照できました", err)
	}
}
