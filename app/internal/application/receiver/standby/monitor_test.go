package standby

import (
	"context"
	"errors"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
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
		err := wait(ctx, signals, func() error { return rdphost.ErrSignedIn }, nil)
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
