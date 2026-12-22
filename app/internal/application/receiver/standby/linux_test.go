//go:build linux && !android

package standby

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func linuxSocket(t *testing.T) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("一般ユーザーのソケットを使用します")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	listener, err := net.Listen("unix", filepath.Join(dir, "sandwich-wayvnc.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return dir
}

func TestLinuxStopped(t *testing.T) {
	dir := linuxSocket(t)
	if err := os.WriteFile(filepath.Join(dir, "receiving-stopped"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), filepath.Join(dir, "endpoint"), origin); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestLinuxUnregistered(t *testing.T) {
	dir := linuxSocket(t)
	if err := Run(t.Context(), filepath.Join(dir, "endpoint"), origin); !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal(err)
	}
}

func TestLinuxMissing(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	if err := Run(t.Context(), filepath.Join(t.TempDir(), "endpoint"), origin); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestLinuxCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()
	if err := Run(ctx, filepath.Join(t.TempDir(), "endpoint"), origin); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
