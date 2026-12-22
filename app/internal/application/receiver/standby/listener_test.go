package standby

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const origin = "https://example.org/"

func TestStopped(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "receiving-stopped"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	err := listen(t.Context(), listener{file: endpoint(t, dir), origin: origin, check: func() error {
		t.Fatal("停止中に標準RDPを照会しました")

		return nil
	}, configure: nil})
	if !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestDisabled(t *testing.T) {
	err := listen(t.Context(), listener{file: endpoint(t, t.TempDir()), origin: origin, check: func() error { return rdphost.ErrDisabled }, configure: nil})
	if !errors.Is(err, rdphost.ErrDisabled) {
		t.Fatal(err)
	}
}

func TestMissingRegistration(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	file := endpoint(t, dir)

	err := listen(t.Context(), listener{file: file, origin: origin, check: func() error { return nil }, configure: nil})
	if !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal(err)
	}

	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != filepath.Base(file) {
		t.Fatal("未登録の状態で登録情報を作成しました", err)
	}
}

func TestRegistrationLost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		signals := signaling.New(origin)
		signals.Recovery = &signaling.Recovery{}

		signals.Receiver = func(context.Context) (*signaling.Receiver, error) { return nil, signaling.ErrRegistration }
		if err := wait(t.Context(), signals, func() error { return nil }); !errors.Is(err, context.Canceled) {
			t.Fatal("登録が失効した受付が残りました", err)
		}
	})
}

func TestStopWhileStarting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		signals := signaling.New(origin)
		signals.Recovery = &signaling.Recovery{}
		stopped := false
		signals.Receiver = func(run context.Context) (*signaling.Receiver, error) {
			cancel()
			<-run.Done()
			stopped = true

			return nil, run.Err()
		}
		_ = wait(ctx, signals, func() error { return nil })
		synctest.Wait()

		if !stopped {
			t.Fatal("受信停止後も登録確認が続いています")
		}
	})
}
