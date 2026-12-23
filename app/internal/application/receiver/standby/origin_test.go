package standby

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

func endpoint(t *testing.T, dir string) string {
	t.Helper()

	file := filepath.Join(dir, "endpoint")
	if err := os.WriteFile(file, []byte(origin), 0o600); err != nil {
		t.Fatal(err)
	}

	return file
}

func TestEquivalentOrigin(t *testing.T) {
	file := filepath.Join(t.TempDir(), "endpoint")
	if err := os.WriteFile(file, []byte("wss://EXAMPLE.org:443"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := listen(t.Context(), listener{file: file, origin: origin, check: func() error { return rdphost.ErrDisabled }, configure: nil})
	if !errors.Is(err, rdphost.ErrDisabled) {
		t.Fatal("同じ仲介先を別の設定と判定しました", err)
	}
}

func TestChangedOrigin(t *testing.T) {
	file := endpoint(t, t.TempDir())
	synctest.Test(t, func(t *testing.T) {
		changed := false

		err := listen(t.Context(), listener{file: file, origin: origin, check: func() error {
			if changed {
				return rdphost.ErrSignedIn
			}

			if err := os.WriteFile(file, []byte("https://other.example/"), 0o600); err != nil {
				t.Fatal(err)
			}

			changed = true

			return rdphost.ErrStopped
		}, configure: nil})
		if !errors.Is(err, os.ErrPermission) {
			t.Fatal("設定変更後にも以前の仲介先で起動を続けました", err)
		}
	})
}

func TestRemovedOrigin(t *testing.T) {
	file := endpoint(t, t.TempDir())
	synctest.Test(t, func(t *testing.T) {
		err := listen(t.Context(), listener{file: file, origin: origin, check: func() error {
			if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}

			return rdphost.ErrStopped
		}, configure: nil})
		if !errors.Is(err, os.ErrPermission) {
			t.Fatal("設定削除後にも起動を続けました", err)
		}
	})
}

func TestMonitorOrigin(t *testing.T) {
	file := endpoint(t, t.TempDir())
	available := guard(endpointGuard{file: file, origin: origin, check: func() error { return nil }})
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- monitor(ctx, available) }()
		time.Sleep(1500 * time.Millisecond)

		select {
		case err := <-done:
			t.Fatal("設定を変更する前に停止しました", err)
		default:
		}

		if err := os.WriteFile(file, []byte("https://other.example/"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := <-done; !errors.Is(err, os.ErrPermission) {
			t.Fatal("以前の仲介先で受付が続いています", err)
		}
	})
}
