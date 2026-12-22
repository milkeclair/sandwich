//go:build linux && !android

package standby

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func linuxDir(t *testing.T) string {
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
	return dir
}

func linuxSocket(t *testing.T) string {
	t.Helper()
	dir := linuxDir(t)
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
	if err := Run(t.Context(), endpoint(t, dir), origin); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestLinuxUnregistered(t *testing.T) {
	dir := linuxSocket(t)
	if err := Run(t.Context(), endpoint(t, dir), origin); !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal(err)
	}
}

func TestLinuxMissing(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	if err := Run(t.Context(), endpoint(t, t.TempDir()), origin); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestLinuxCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()
	if err := Run(ctx, endpoint(t, t.TempDir()), origin); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestLinuxLateSocket(t *testing.T) {
	dir := linuxDir(t)
	file := endpoint(t, dir)
	synctest.Test(t, func(t *testing.T) {
		time.AfterFunc(500*time.Millisecond, func() {
			listener, err := net.Listen("unix", filepath.Join(dir, "sandwich-wayvnc.sock"))
			if err != nil {
				t.Error(err)
				return
			}
			t.Cleanup(func() { _ = listener.Close() })
		})
		if err := Run(t.Context(), file, origin); !errors.Is(err, signaling.ErrRegistration) {
			t.Fatal("画面の準備後に端末登録まで確認できません", err)
		}
	})
}

func TestLinuxStartupLimit(t *testing.T) {
	file := endpoint(t, linuxDir(t))
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err := Run(t.Context(), file, origin)
		if !errors.Is(err, os.ErrNotExist) || time.Since(start) != 7*time.Second {
			t.Fatal("画面の準備を3回待って終了しません", time.Since(start), err)
		}
	})
}

func TestLinuxPausedBeforeSocket(t *testing.T) {
	dir := linuxDir(t)
	file := endpoint(t, dir)
	synctest.Test(t, func(t *testing.T) {
		time.AfterFunc(500*time.Millisecond, func() {
			if err := os.WriteFile(filepath.Join(dir, "receiving-stopped"), nil, 0o600); err != nil {
				t.Error(err)
			}
		})
		if err := Run(t.Context(), file, origin); !errors.Is(err, os.ErrPermission) {
			t.Fatal("画面の準備中に受信停止を反映できません", err)
		}
	})
}
