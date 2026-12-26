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

func TestServiceProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		var checkpoint uint32

		err := prepare(t.Context(), func() error {
			elapsed := time.Since(started)
			if elapsed >= 9*time.Second {
				return nil
			}

			if elapsed%(3*time.Second) == 0 {
				checkpoint++
			}

			return &rdphost.Starting{Checkpoint: checkpoint, WaitHint: 4 * time.Second}
		})
		if err != nil || time.Since(started) != 9*time.Second {
			t.Fatal("起動が完了する前に受付を終了しました", time.Since(started), err)
		}
	})
}

func TestServiceStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()

		err := prepare(t.Context(), func() error { return rdphost.ErrStopped })
		if !errors.Is(err, rdphost.ErrStopped) || time.Since(started) != 7*time.Second {
			t.Fatal("停止したサービスの再確認回数が変わりました", err)
		}
	})
}

func TestStalledService(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		pending := &rdphost.Starting{Checkpoint: 1, WaitHint: 10 * time.Second}

		err := prepare(t.Context(), func() error { return pending })
		if !errors.Is(err, pending) || time.Since(start) != pending.WaitHint {
			t.Fatal("進捗が止まったときの待機期限が違います", err)
		}
	})
}

func TestPendingDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var checkpoint uint32

		err := prepare(t.Context(), func() error {
			checkpoint++

			return &rdphost.Starting{Checkpoint: checkpoint, WaitHint: 2 * time.Second}
		})
		if err == nil || time.Since(start) != time.Minute {
			t.Fatal("進捗が続いた場合に起動待ちを打ち切れません", err)
		}
	})
}

func TestServicePolicy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()

		err := prepare(t.Context(), func() error {
			if time.Since(start) >= 2*time.Second {
				return rdphost.ErrAuthentication
			}

			return &rdphost.Starting{WaitHint: time.Minute}
		})
		if !errors.Is(err, rdphost.ErrAuthentication) || time.Since(start) != 2*time.Second {
			t.Fatal("待機中の認証要件の変更を見落としました", err)
		}
	})
}

func TestServiceCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		calls := 0

		err := prepare(ctx, func() error {
			calls++

			return &rdphost.Starting{WaitHint: time.Minute}
		})
		if !errors.Is(err, context.DeadlineExceeded) || calls != 1 {
			t.Fatal("キャンセル後に再確認しました", err, calls)
		}
	})
}

func TestServicePause(t *testing.T) {
	dir := t.TempDir()
	file := endpoint(t, dir)
	synctest.Test(t, func(t *testing.T) {
		check := guard(endpointGuard{file: file, origin: origin, check: func() error {
			if err := os.WriteFile(filepath.Join(dir, "receiving-stopped"), nil, 0o600); err != nil {
				t.Fatal(err)
			}

			return &rdphost.Starting{WaitHint: time.Minute}
		}})

		if err := prepare(t.Context(), check); !errors.Is(err, os.ErrPermission) {
			t.Fatal("サービス起動中の受信停止を確認できません", err)
		}
	})
}

func TestMissingEstimate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		pending := &rdphost.Starting{}

		err := prepare(t.Context(), func() error { return pending })
		if !errors.Is(err, pending) || time.Since(started) != 7*time.Second {
			t.Fatal("待ち時間が不明な状態で再確認の上限が変わりました", err)
		}
	})
}

func TestChangingEstimate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()

		err := prepare(t.Context(), func() error {
			return &rdphost.Starting{Checkpoint: 1, WaitHint: time.Since(started) + 3*time.Second}
		})
		if err == nil || time.Since(started) != 3*time.Second {
			t.Fatal("進捗が止まったまま待機を延長しました", err)
		}
	})
}
