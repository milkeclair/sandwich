//go:build linux && !android

package wailsapi

import (
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

func TestServiceMissingKey(t *testing.T) {
	testConfig(t)
	t.Setenv("STATE_DIRECTORY", os.Getenv("XDG_CONFIG_HOME"))
	t.Setenv("CREDENTIALS_DIRECTORY", "")
	if devices, err := OpenStandby(t.Context(), firstOrigin); devices != nil || !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("サービスの鍵がないのに個人の保管庫を選択しました", err)
	}
}

func TestServiceMissingDB(t *testing.T) {
	path := testConfig(t)
	if devices, err := openRegistration(t.Context(), firstOrigin, path, nil); devices != nil || !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("未登録で復旧を開始しました", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("復旧起動でDBを作成しました", err)
	}
}

func TestServiceUnsealed(t *testing.T) {
	path := testConfig(t)
	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	openIdentity(t, filepath.Dir(path), root).Close()
	if devices, err := openRegistration(t.Context(), firstOrigin, path, root); devices != nil || !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("保管鍵を署名鍵として扱いました", err)
	}
}

func TestServiceReopen(t *testing.T) {
	path := testConfig(t)
	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	first := openIdentity(t, filepath.Dir(path), root)
	if err := first.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}
	expected := authentication.Identity(first.key)
	first.Close()
	devices, err := openRegistration(t.Context(), firstOrigin, path, root)
	if err != nil {
		t.Fatal(err)
	}
	defer devices.Close()
	clear(root)
	if authentication.Identity(devices.key) != expected || devices.tickets.Key != nil {
		t.Fatal("保管鍵を残さずに同じ署名鍵を復元できません")
	}
}

func TestServiceWrongKey(t *testing.T) {
	path := testConfig(t)
	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	first := openIdentity(t, filepath.Dir(path), root)
	if err := first.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}
	first.Close()
	_, other, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := openRegistration(t.Context(), firstOrigin, path, other); d != nil || !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("別の保管鍵で署名鍵を復元しました", err)
	}
}

func TestServiceLinkedDB(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if privateDB(link) {
		t.Fatal("登録先のシンボリックリンクを受け付けました")
	}
}
