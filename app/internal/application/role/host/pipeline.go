package host

import (
	"context"
	"time"
)

// 圧縮中に前の送出が終わる範囲に限り、1枚だけ先に取得する。
// 長い送出待ちでは直前の入力を反映した画像を取得できる方を優先する。
func (p *pacer) nearEnd() bool {
	const maxLead = 4 * time.Millisecond

	if p.wait == nil || p.bps <= 0 || len(p.packets) == 0 {
		return false
	}

	quota := byteRate(p.bps) * int64(maxLead) / int64(time.Second)
	for _, packet := range p.packets {
		quota -= int64(packet.MarshalSize())
		if quota < 0 {
			return false
		}
	}

	return true
}

func (p *pacer) drain(ctx context.Context) error {
	for p.wait != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-p.wait:
			if err := p.flush(ctx); err != nil {
				return err
			}
		}
	}

	return nil
}

func (f *output) nextPicture(ctx context.Context, view selection) (picture, error) {
	if f.size.fixed && f.last != nil && time.Now().Before(f.cadence.next) {
		return picture{encoded: []byte{}}, nil
	}

	if f.sender.wait == nil {
		return f.capture(view), nil
	}

	done := make(chan error, 1)
	go func() { done <- f.sender.drain(ctx) }()
	frame := f.capture(view)
	err := <-done

	if f.metrics != nil {
		f.metrics.overlaps++
	}

	return frame, err
}
