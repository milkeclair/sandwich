package standby

import (
	"context"
	"errors"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

type startupWait struct {
	limit, progress time.Time
	checkpoint      uint32
	retries         int
}

// 受付を占有する前にOSの準備を待つ。待機中も受信停止や設定の変更を再確認する。
func prepare(ctx context.Context, available func() error) error {
	wait := startupWait{limit: time.Now().Add(time.Minute)}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		err := available()

		delay := wait.delay(err)
		if delay <= 0 {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}

func (w *startupWait) delay(err error) time.Duration {
	pending, starting := errors.AsType[*rdphost.Starting](err)
	if starting && pending.WaitHint > 0 {
		return w.next(pending)
	}

	if !starting && !errors.Is(err, rdphost.ErrStopped) && !errors.Is(err, errSwitching) {
		return 0
	}

	delays := [...]time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	if w.retries >= len(delays) {
		return 0
	}

	delay := delays[w.retries]
	w.retries++

	return min(delay, time.Until(w.limit))
}

func (w *startupWait) next(pending *rdphost.Starting) time.Duration {
	// 同じ進捗のまま待ち時間だけが更新されても期限を延ばさない。
	if w.progress.IsZero() || pending.Checkpoint > w.checkpoint {
		w.checkpoint = pending.Checkpoint
		w.progress = time.Now().Add(pending.WaitHint)
	}

	return min(time.Second, time.Until(w.limit), time.Until(w.progress))
}
