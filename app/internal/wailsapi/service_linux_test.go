//go:build linux && !android

package wailsapi

import (
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestServiceMissingKey(t *testing.T) {
	testConfig(t)
	t.Setenv("STATE_DIRECTORY", os.Getenv("XDG_CONFIG_HOME"))
	t.Setenv("CREDENTIALS_DIRECTORY", "")

	if devices, err := OpenStandby(t.Context(), firstOrigin, filepath.Join(t.TempDir(), "receiving-stopped")); devices != nil || !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("サービスの鍵がないのに個人の保管庫を選択しました", err)
	}
}

func TestServiceMissingDB(t *testing.T) {
	path := testConfig(t)
	if devices, err := openRegistration(t.Context(), registration{origin: firstOrigin, path: path, unlock: nil}); devices != nil || !errors.Is(err, keystore.ErrLocked) {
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

	openIdentity(t, identitySource{dir: filepath.Dir(path), root: root}).Close()

	if devices, err := openRegistration(t.Context(), registration{origin: firstOrigin, path: path, unlock: signingKey(t, identitySource{dir: filepath.Dir(path), root: root})}); devices != nil || !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("保管鍵を署名鍵として扱いました", err)
	}
}

func TestServiceReopen(t *testing.T) {
	path := testConfig(t)
	expected, unlock := serviceReopenCredentials(t, filepath.Dir(path))
	devices, err := openRegistration(t.Context(), registration{origin: firstOrigin, path: path, unlock: unlock})
	clear(unlock)

	if err != nil {
		t.Fatal(err)
	}

	defer devices.Close()

	if authentication.Identity(devices.profile.key) != expected || devices.profile.tickets.Key != nil {
		t.Fatal("保管鍵を残さずに同じ署名鍵を復元できません")
	}
}

func serviceReopenCredentials(t *testing.T, dir string) (pairing.Device, []byte) {
	t.Helper()

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	defer clear(root)

	first := openIdentity(t, identitySource{dir: dir, root: root})
	if err := first.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	expected := authentication.Identity(first.profile.key)
	first.Close()
	signing := keystore.Signing{Dir: dir, Root: root}

	unlock, err := signing.ServiceCredential()
	if err != nil {
		t.Fatal(err)
	}

	return expected, unlock
}

func TestServiceWrongKey(t *testing.T) {
	path := testConfig(t)

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	first := openIdentity(t, identitySource{dir: filepath.Dir(path), root: root})
	if err := first.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	first.Close()

	_, other, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	if d, err := openRegistration(t.Context(), registration{origin: firstOrigin, path: path, unlock: signingKey(t, identitySource{dir: filepath.Dir(path), root: other})}); d != nil || !errors.Is(err, keystore.ErrLocked) {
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

	if _, ok := privateDB(link); ok {
		t.Fatal("登録先のシンボリックリンクを受け付けました")
	}
}

func signingKey(t *testing.T, source identitySource) []byte {
	t.Helper()
	scope := filepath.Base(source.dir)
	seed := source.root.Seed()
	defer clear(seed)

	key, err := hkdf.Key(sha256.New, seed, nil, "sandwich/signing/v1/"+scope, sha256.Size)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func TestServiceLogout(t *testing.T) {
	path := testConfig(t)

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	owner := openIdentity(t, identitySource{dir: filepath.Dir(path), root: root})
	if err := owner.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := owner.Write(savedGrant); err != nil {
		t.Fatal(err)
	}

	if token, err := owner.Cached(); err != nil || token != "sample" {
		t.Fatal("通常画面の認証を準備できません", err)
	}

	service, err := openRegistration(t.Context(), registration{origin: owner.profile.origin, path: path, unlock: signingKey(t, identitySource{dir: filepath.Dir(path), root: root})})
	if err != nil {
		t.Fatal(err)
	}
	defer service.Close()

	if err := service.Write(""); !errors.Is(err, keystore.ErrLocked) {
		t.Error("復旧側がログイン情報の削除を受け付けました", err)
	}

	if token, err := owner.Cached(); err != nil || token != "sample" {
		t.Fatal("通常画面のログインが消えました", err)
	}
}
