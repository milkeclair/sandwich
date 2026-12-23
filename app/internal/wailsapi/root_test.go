//go:build linux && !android && cgo && integration

package wailsapi

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestMissingRoot(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	origin := "https://" + rand.Text() + ".example/"
	scope := sha256.Sum256([]byte(origin))

	dir := filepath.Join(root, "sandwich", fmt.Sprintf("%x", scope[:16]))
	if err := os.MkdirAll(dir, privateDir); err != nil {
		t.Fatal(err)
	}

	conn, err := db.Open(t.Context(), filepath.Join(dir, "devices.db"))
	if err != nil {
		t.Fatal(err)
	}

	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}

	devices := NewDevices(origin)
	defer devices.Close()

	if _, err = devices.Receiver(t.Context()); !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("既存DBに対して鍵の欠落を検出できない", err)
	}
}

func TestRootRestart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	origin := "https://" + rand.Text() + ".example/"

	devices := NewDevices(origin)
	if err := devices.open(); err != nil {
		t.Fatal(err)
	}

	deviceID := authentication.Identity(devices.profile.key).ID
	devices.Close()
	next := NewDevices(origin)
	defer next.Close()

	if err := next.open(); err != nil {
		t.Fatal(err)
	}

	if authentication.Identity(next.profile.key).ID != deviceID {
		t.Fatal("再起動で端末IDが変わった")
	}
}

func TestUnregisteredStartup(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	origin := "https://" + rand.Text() + ".example/"

	path, err := devicePath(origin)
	if err != nil {
		t.Fatal(err)
	}

	devices := NewDevices(origin)
	defer devices.Close()

	if receiver, err := devices.Receiver(t.Context()); receiver != nil || err != nil {
		t.Fatal("受信登録のない端末で起動できない", err)
	}

	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatal("受付の確認だけで未登録端末の保存先を作成した", err)
	}
}

func TestEnrollmentAfterStartup(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	origin := "https://" + rand.Text() + ".example/"
	devices := NewDevices(origin)
	defer devices.Close()

	if _, err := devices.Receiver(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := devices.open(); err != nil {
		t.Fatal(err)
	}

	if err := devices.profile.store.SetReceiver(t.Context(), pairing.Reception{Sealed: devices.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	devices.Close()
	next := NewDevices(origin)
	defer next.Close()

	if receiver, err := next.Receiver(t.Context()); err != nil || receiver == nil {
		t.Fatal("初回設定後に受信登録を復元できない", err)
	}
}
