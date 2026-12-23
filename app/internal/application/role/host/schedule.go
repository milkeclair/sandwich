package host

import (
	"context"
	"time"
)

func beforeFrame(incoming <-chan command, handle func(command) string) string {
	// 新着分まで待つと、マウスを動かし続ける間に描画が止まる。
	for range len(incoming) {
		if reason := handle(<-incoming); reason != "" {
			return reason
		}
	}

	return ""
}

// 送出待ちの間に画面を取得すると、その間の操作が次の映像に反映されない。
// 取得の要求だけを1件残し、最後のパケットを書き込んでから画面を読む。
func (f *output) tick() bool {
	if f.sender.wait == nil {
		return true
	}

	if f.pending && f.metrics != nil {
		f.metrics.coalesced++
	}

	f.pending = true

	return false
}

func (f *output) resume() bool {
	if f.sender.wait != nil || !f.pending {
		return false
	}

	f.pending = false

	return true
}

type frameLoop struct {
	deadline, ticks <-chan time.Time
	incoming        <-chan command
	handle          func(command) string
}

func (f *output) awaitFrame(ctx context.Context, loop frameLoop) string {
	for {
		select {
		case <-ctx.Done():
			return end
		case <-loop.deadline:
			return "操作側で最初の画面の表示を確認できませんでした。"
		case cmd := <-loop.incoming:
			if reason := loop.handle(cmd); reason != "" {
				return reason
			}

			continue
		case <-f.sender.wait:
			if f.sender.flush(ctx) != nil {
				return end
			}

			if !f.resume() {
				continue
			}
		case <-loop.ticks:
			if !f.tick() {
				continue
			}
		}

		return beforeFrame(loop.incoming, loop.handle)
	}
}
