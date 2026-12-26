package standby

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestConsoleHandoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		signals := signaling.New(origin)
		signals.Recovery = &signaling.Recovery{}
		released := make(chan struct{})
		signals.Receiver = func(run context.Context) (*signaling.Receiver, error) {
			defer close(released)
			<-run.Done()

			return nil, run.Err()
		}
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()

		err := wait(ctx, signals, func() error { return rdphost.ErrSignedIn })
		if !errors.Is(err, rdphost.ErrSignedIn) {
			t.Fatal("現地でのログインを検出できません", err)
		}

		select {
		case <-released:
		case <-ctx.Done():
			t.Fatal("復旧用の受付が残っています")
		}
	})
}

func TestConsoleTransition(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		err := monitor(ctx, func() error { return errSwitching })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("画面切り替えでログインが中断されました", err)
		}
	})
}

func TestMonitorPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		err := monitor(ctx, func() error { return os.ErrPermission })
		if !errors.Is(err, os.ErrPermission) {
			t.Fatal("受信停止後も復旧を待ち続けています", err)
		}
	})
}

func TestMonitorUnknownSettings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		err := monitor(ctx, func() error { return rdphost.ErrUnavailable })
		if !errors.Is(err, rdphost.ErrUnavailable) {
			t.Fatal("標準RDPの設定を確認できない状態で受付を続けました", err)
		}
	})
}

func TestStopBeforeRelay(t *testing.T) {
	dir := t.TempDir()
	available := guard(endpointGuard{file: endpoint(t, dir), origin: origin, check: func() error { return nil }})
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		signals := signaling.New(origin)
		started := false
		signals.Recovery = &signaling.Recovery{Serve: func(context.Context, *peer.Link) { started = true }}
		ready := make(chan struct{})
		signals.Receiver = func(run context.Context) (*signaling.Receiver, error) {
			close(ready)
			<-run.Done()

			return nil, run.Err()
		}
		done := make(chan error, 1)
		go func() { done <- wait(ctx, signals, available) }()
		<-ready
		signals.Recovery.Serve(ctx, nil)

		if !started {
			t.Fatal("停止前に中継を開始できません")
		}

		started = false

		if err := os.WriteFile(filepath.Join(dir, "receiving-stopped"), nil, 0o600); err != nil {
			t.Fatal(err)
		}

		signals.Recovery.Serve(ctx, nil)
		cancel()

		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}

		if started {
			t.Fatal("受信停止の保存後に中継を開始しました")
		}
	})
}

func TestIdleWithdrawal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		signals := signaling.New(origin)
		signals.Recovery = &signaling.Recovery{}
		var started atomic.Bool
		signals.Receiver = func(run context.Context) (*signaling.Receiver, error) {
			if !started.Swap(true) {
				<-run.Done()

				return nil, run.Err()
			}

			return nil, nil
		}
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		err := wait(ctx, signals, func() error { return nil })
		if !errors.Is(err, signaling.ErrRegistration) {
			t.Fatal("最後の許可を撤回しても復旧受付が終了しません", err)
		}
	})
}
