package wailsapi

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type identitySource struct {
	dir  string
	root ed25519.PrivateKey
}

func openIdentity(t *testing.T, identity identitySource) *Devices {
	t.Helper()
	dir, root := identity.dir, identity.root

	conn, err := db.Open(t.Context(), filepath.Join(dir, "devices.db"))
	if err != nil {
		t.Fatal(err)
	}

	devices := NewDevices("https://desk.example.org/")
	t.Cleanup(devices.Close)

	if err := devices.restore(t.Context(), pairing.Store{DB: conn}, keystore.Tickets{Dir: dir, Key: bytes.Clone(root)}); err != nil {
		_ = conn.Close()
		t.Fatal(err)
	}

	return devices
}

func TestReopenIdentity(t *testing.T) {
	dir := t.TempDir()

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	devices := openIdentity(t, identitySource{dir: dir, root: root})

	first := authentication.Identity(devices.profile.key)
	if err := devices.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	next := authentication.Identity(devices.profile.key)
	if first.ID == next.ID || first.Key == next.Key {
		t.Fatal("再登録で端末鍵とIDが変わらない")
	}

	devices.Close()

	if got := authentication.Identity(openIdentity(t, identitySource{dir: dir, root: root}).profile.key); got != next {
		t.Fatal("再起動で端末が変わった")
	}
}

func TestKeepLogin(t *testing.T) {
	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()

	devices := openIdentity(t, identitySource{dir: dir, root: root})
	if err := devices.Write(savedGrant); err != nil {
		t.Fatal(err)
	}

	if err := devices.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	devices.Close()

	if ticket, err := openIdentity(t, identitySource{dir: dir, root: root}).Cached(); err != nil || ticket != "sample" {
		t.Fatal("本人確認を再利用できない", err)
	}
}

func TestStaleEnrollment(t *testing.T) {
	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	devices := openIdentity(t, identitySource{dir: t.TempDir(), root: root})
	if err := devices.Write(savedGrant); err != nil {
		t.Fatal(err)
	}

	raw := devices.Directory(`{"action":"enroll"}`, DirectoryAccess{Busy: false, Claim: func(string) bool { return false }})

	var response result
	if json.Unmarshal([]byte(raw), &response) != nil || !response.Failed || !devices.profile.key.Equal(root) {
		t.Fatal("未登録通知のない要求で鍵を変更できた")
	}
}

func TestIdentityConflict(t *testing.T) {
	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	first := openIdentity(t, identitySource{dir: dir, root: root})

	second := openIdentity(t, identitySource{dir: dir, root: root})
	if err := first.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := second.rotate(t.Context()); err == nil || !second.profile.key.Equal(root) {
		t.Fatal("保存できない鍵を使い始めた")
	}
}
