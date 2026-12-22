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
	id := authentication.Identity(devices.key).ID
	devices.Close()
	next := NewDevices(origin)
	defer next.Close()
	if err := next.open(); err != nil {
		t.Fatal(err)
	}
	if authentication.Identity(next.key).ID != id {
		t.Fatal("再起動で端末IDが変わった")
	}
}
