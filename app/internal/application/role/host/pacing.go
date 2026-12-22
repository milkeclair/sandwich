package host

import (
	"context"
	"time"

	"github.com/pion/rtp"
)

const (
	// VP9の平均目標をそのまま上限にすると、通常のフレームでも次の取得時刻に間に合わない。
	targetBPS  = 4_000_000
	burstBytes = 2 * mtu
)

type budget struct {
	last   time.Time
	credit int64
}

func (b *budget) reserve(now time.Time, size int, bps int64) time.Duration {
	const second = int64(time.Second)
	const rateFactor = 5
	const divisor = 2 * 8
	rate := bps * rateFactor / divisor
	delta := min(now.Sub(b.last), time.Second)
	b.last = now
	b.credit = min(burstBytes*second, b.credit+int64(delta)*rate)

	cost := int64(size) * second
	if cost > b.credit {
		return time.Duration((cost - b.credit + rate - 1) / rate)
	}

	b.credit -= cost

	return 0
}

type schedule struct {
	bps    int64
	budget budget
	wait   <-chan time.Time
	timer  *time.Timer
}

type transmission struct {
	start   time.Time
	metrics *measurements
	encode  time.Duration
	size    int
}

type pacer struct {
	schedule
	transmission
	packets []*rtp.Packet
	stream  *videoTrack
}

func (p *pacer) stop() {
	if p.timer != nil {
		p.timer.Stop()
	}
}

func (p *pacer) send(ctx context.Context, stream *videoTrack, encoded []byte, captured time.Time, elapsed time.Duration, metrics *measurements) error {
	p.start = time.Now()
	p.metrics, p.encode, p.size = metrics, elapsed, len(encoded)
	p.stream = stream
	p.packets = stream.split(encoded, captured)

	return p.flush(ctx)
}

func (p *pacer) flush(ctx context.Context) error {
	p.wait = nil
	for len(p.packets) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}

		packet := p.packets[0]
		if pause := p.budget.reserve(time.Now(), packet.MarshalSize(), p.bps); pause > 0 {
			if p.timer == nil {
				p.timer = time.NewTimer(pause)
			} else {
				p.timer.Reset(pause)
			}

			p.wait = p.timer.C

			return nil
		}

		if err := p.stream.track.WriteRTP(packet); err != nil {
			return err
		}

		p.packets = p.packets[1:]
	}

	p.packets = nil
	if p.metrics != nil {
		p.metrics.record(p.metrics.frame, p.encode, time.Since(p.start), p.size)
		p.metrics = nil
	}

	return nil
}
