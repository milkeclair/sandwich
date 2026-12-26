//go:build windows

package rdphost

import (
	"context"
	"errors"
	"time"
)

// ErrConsoleHandoff は同じ Windows セッションを安全にコンソールへ移せなかったことを示す。
var ErrConsoleHandoff = errors.New("物理コンソールへのセッション引き継ぎに失敗しました")

// ConsoleHandoff は準備開始時の RDP と空の物理コンソールのセッションを記録する。
type ConsoleHandoff struct {
	remote, console uint32
}

func handoffSessions(remote, console uint32) (ConsoleHandoff, error) {
	const detached = ^uint32(0)

	if remote == 0 || console == 0 || remote == detached || console == detached || remote == console {
		return ConsoleHandoff{}, ErrConsoleHandoff
	}

	return ConsoleHandoff{remote: remote, console: console}, nil
}

func (h ConsoleHandoff) await(ctx context.Context, active func() uint32) error {
	const (
		limit    = 5 * time.Second
		interval = 50 * time.Millisecond
	)

	wait, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := wait.Err(); err != nil {
			return errors.Join(ErrConsoleHandoff, err)
		}

		if active() == h.remote {
			return nil
		}

		select {
		case <-wait.Done():
			return errors.Join(ErrConsoleHandoff, wait.Err())
		case <-ticker.C:
		}
	}
}
