package standby

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func TestServiceStarting(t *testing.T) {
	file := endpoint(t, t.TempDir())
	synctest.Test(t, func(t *testing.T) {
		checks := 0

		err := listen(t.Context(), listener{file: file, origin: origin, check: func() error {
			checks++
			if checks == 1 {
				return rdphost.ErrStopped
			}

			return rdphost.ErrSignedIn
		}, configure: nil})
		if !errors.Is(err, rdphost.ErrSignedIn) {
			t.Fatal("サービス起動後の現地サインインを確認できません", err)
		}
	})
}

func TestConsoleStarting(t *testing.T) {
	file := endpoint(t, t.TempDir())
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var times []time.Duration

		err := listen(t.Context(), listener{file: file, origin: origin, check: func() error {
			times = append(times, time.Since(start))

			return errSwitching
		}, configure: nil})
		if !errors.Is(err, errSwitching) || !slices.Equal(times, []time.Duration{0, time.Second, 3 * time.Second, 7 * time.Second}) {
			t.Fatal("初回と3回の再確認", times, err)
		}
	})
}

func TestPauseDuringStartup(t *testing.T) {
	dir := t.TempDir()
	file := endpoint(t, dir)
	synctest.Test(t, func(t *testing.T) {
		err := listen(t.Context(), listener{file: file, origin: origin, check: func() error {
			if err := os.WriteFile(filepath.Join(dir, "receiving-stopped"), nil, 0o600); err != nil {
				t.Fatal(err)
			}

			return rdphost.ErrStopped
		}, configure: nil})
		if !errors.Is(err, os.ErrPermission) {
			t.Fatal("待機中の受信停止を確認できません", err)
		}
	})
}

func TestCancelStartup(t *testing.T) {
	file := endpoint(t, t.TempDir())
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
		defer cancel()

		err := listen(ctx, listener{file: file, origin: origin, check: func() error { return errSwitching }, configure: nil})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("起動待ちがキャンセルされません", err)
		}
	})
}

func TestUnsafeSettings(t *testing.T) {
	file := endpoint(t, t.TempDir())
	checks := 0

	err := listen(t.Context(), listener{file: file, origin: origin, check: func() error {
		checks++

		return rdphost.ErrAuthentication
	}, configure: nil})
	if !errors.Is(err, rdphost.ErrAuthentication) || checks != 1 {
		t.Fatal("認証要件を満たさないときに再試行しました", checks, err)
	}
}

func TestReadyAfterDelay(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	file := filepath.Join(dir, "endpoint")

	const target = "https://example.net:8443/"
	if err := os.WriteFile(file, []byte(target), 0o600); err != nil {
		t.Fatal(err)
	}

	synctest.Test(t, func(t *testing.T) {
		start := time.Now()

		err := listen(t.Context(), listener{file: file, origin: target, check: func() error {
			if time.Since(start) < time.Second {
				return rdphost.ErrStopped
			}

			return nil
		}, configure: func(context.Context, *wailsapi.Devices) (*signaling.Recovery, error) {
			t.Error("未登録の端末で復旧を開始しました")

			return nil, nil
		}})
		if !errors.Is(err, signaling.ErrRegistration) {
			t.Fatal("サービス起動後に受信登録を確認できません", err)
		}
	})
}
