package host

import (
	"image"
	"time"
)

type cadence struct {
	due, next time.Time
}

type frameCost struct {
	bytes, bps, encoder int
	interval            time.Duration
}

// 圧縮器の公称fpsは初期化時のままにする。変更のたびに再初期化すると
// 大きなキーフレームが必要になるため、取得前にだけ間引く。
func (q quality) encoderRate(original image.Point) int {
	if !q.size.fixed {
		return q.bps
	}

	pixels := fit(original, q.size.limit)
	// 1画素あたり0.08ビットを1枚の予算の目安とし、両コーデックの設定範囲に収める。
	const maxRate = 50_000_000
	const numerator, divisor = 2, 25
	floor := int64(pixels.X) * int64(pixels.Y) * int64(q.fps) * numerator / divisor

	return max(q.bps, int(min(floor, maxRate)))
}

// フレームの実サイズで次の取得時刻を決める。静止中の余りで急に送信しない。
func (c *cadence) charge(now time.Time, cost frameCost) {
	if cost.bps <= 0 {
		return
	}

	const bits = 8

	duration := time.Duration(int64(cost.bytes) * bits * int64(time.Second) / int64(cost.bps))
	if c.due.Before(now.Add(-cost.interval)) {
		c.due = now
	}

	// キーフレームの直後だけ長く停止しないように、超過分を後続の周期にも配分する。
	const backlog = 4 * time.Second
	const shortest, longest = 150 * time.Millisecond, 400 * time.Millisecond
	gap := max(shortest, min(longest, 2*cost.interval*time.Duration(cost.encoder)/time.Duration(cost.bps)))
	c.due = now.Add(min(backlog, c.due.Sub(now)+duration))
	c.next = now.Add(min(gap-time.Millisecond, c.due.Sub(now)))
}

func (f *output) capture(view selection) picture {
	// モニター・解像度・FPS変更後の先頭は独立画像になる。旧画面の再送待ちを
	// ここで取り込まないと、制限時間の終了後にもう一度全画面を送ってしまう。
	if f.last == nil {
		f.video.refreshed = time.Time{}
		f.cadence = cadence{}
	}

	f.video.refresh(view.Index)

	var timing *timings
	if f.metrics != nil {
		timing = &f.metrics.frame
	}

	started := time.Now()
	if len(f.video.losses) > view.Index && f.video.losses[view.Index].Swap(false) && f.last != nil {
		f.video.rate.reduce(started)
	}

	f.video.rate.update(started, f.video.rate.estimate.Target())
	display := view.Layout[view.Index]
	setting := quality{fps: f.video.fps, bps: f.video.rate.bps, size: f.size}
	encoder := setting.encoderRate(display.Bounds.Size())
	encoded, elapsed := f.video.snapshot(display, captureOptions{fps: f.video.fps, bps: encoder, size: &f.size, measured: timing})

	if f.size.fixed && len(encoded) > 0 {
		f.cadence.charge(started, frameCost{bytes: len(encoded), bps: setting.bps, encoder: encoder, interval: f.video.interval})
	}

	return picture{encoded: encoded, elapsed: elapsed, captured: started}
}
