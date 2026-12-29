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

type packetCost struct {
	size int
	bps  int64
}

func byteRate(bps int64) int64 {
	const rateFactor = 5
	const divisor = 2 * 8

	return bps * rateFactor / divisor
}

func (b *budget) reserve(now time.Time, packet packetCost) time.Duration {
	const second = int64(time.Second)
	rate := byteRate(packet.bps)
	delta := min(now.Sub(b.last), time.Second)
	b.last = now
	// 高帯域ではタイマーの発火が1ms遅れるだけで2パケット分を超える。
	// 遅れを取り戻せる量を1ms分に限り、静止後も最大8パケットで区切る。
	const ceiling = 8 * mtu
	const ticksPerSecond = int64(time.Second / time.Millisecond)
	capacity := min(ceiling, max(burstBytes, rate/ticksPerSecond))
	b.credit = min(capacity*second, b.credit+int64(delta)*rate)

	cost := int64(packet.size) * second
	if cost > b.credit {
		return time.Duration((cost - b.credit + rate - 1) / rate)
	}

	b.credit -= cost

	return 0
}

type schedule struct {
	estimate func() int
	bps      int64
	budget   budget
	wait     <-chan time.Time
	timer    *time.Timer
}

type transmission struct {
	timing          timings
	start, captured time.Time
	metrics         *measurements
	encode, waited  time.Duration
	size            int
}

type pacer struct {
	schedule
	transmission
	load    pressure
	packets []*rtp.Packet
	stream  *videoTrack
}

func (p *pacer) stop() {
	if p.timer != nil {
		p.timer.Stop()
	}
}

type videoFrame struct {
	stream   *videoTrack
	encoded  []byte
	captured time.Time
	elapsed  time.Duration
	metrics  *measurements
}

func (p *pacer) send(ctx context.Context, frame videoFrame) error {
	p.start = time.Now()
	p.captured = frame.captured

	p.waited = 0
	if frame.metrics != nil {
		p.timing = frame.metrics.frame
	}

	p.metrics, p.encode, p.size = frame.metrics, frame.elapsed, len(frame.encoded)
	p.stream = frame.stream
	p.packets = frame.stream.split(frame.encoded, frame.captured)

	return p.flush(ctx)
}

func (p *pacer) flush(ctx context.Context) error {
	// タイマー設定値ではなく、入力の処理なども含めて送出を再開するまでを計る。
	if p.metrics != nil && p.wait != nil {
		p.waited += time.Since(p.budget.last)
	}

	p.wait = nil
	// 大きいキーフレームの送信途中でも、帯域低下を次の画像まで持ち越さない。
	if p.estimate != nil {
		p.bps = min(p.bps, int64(p.estimate()))
	}

	for len(p.packets) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}

		packet := p.packets[0]
		if pause := p.budget.reserve(time.Now(), packetCost{size: packet.MarshalSize(), bps: p.bps}); pause > 0 {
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

	p.complete()

	return nil
}

func (p *pacer) complete() {
	p.packets = nil

	// 送出中に画面やFPSが変わると、次のヘッダーを送るまで集計区間がない。
	if !p.load.start.IsZero() {
		p.load.recordFrame(p.captured, time.Now())
	}

	if p.metrics != nil {
		p.metrics.record(p.timing, sample{elapsed: p.encode, write: time.Since(p.start), wait: p.waited, size: p.size})
		p.metrics = nil
	}
}
