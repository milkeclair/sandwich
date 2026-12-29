package host

import (
	"time"

	"github.com/pion/rtcp"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type bitrate struct {
	estimate *peer.Bandwidth
	changed  time.Time
	reduced  time.Time
	bps      int
	route    peer.Route
}

func (b *bitrate) update(now time.Time, target int) {
	current := b.estimate.Route()
	if current.Revision != b.route.Revision {
		b.route = current
		b.reduced = time.Time{}
		b.bps = min(b.bps, targetBPS)
		b.changed = now
	}

	if b.bps == 0 {
		b.bps = targetBPS
		b.changed = now
	}

	const normal, fast = 10, 4
	// 輻輳後に一度に戻すと、直前まで詰まっていた経路へ再び大きな映像が流れる。
	if target < b.bps {
		b.bps = target
		b.changed = now
	} else if target > b.bps && now.Sub(b.reduced) >= 2*time.Second && now.Sub(b.changed) >= b.interval(target) {
		rise := normal
		if b.bps >= targetBPS {
			rise = fast
		}

		b.bps = min(target, b.bps+b.bps/rise)
		b.changed = now
	}
}

// 帯域の推定が回復した場合も、小さな増分で直前の上限に近づける。
func (b bitrate) interval(target int) time.Duration {
	const step = 250 * time.Millisecond
	if b.bps < targetBPS && target >= b.bps*2 {
		return step
	}

	return time.Second
}

func congested(packet rtcp.Packet, ssrc uint32) bool {
	report, ok := packet.(*rtcp.ReceiverReport)
	if !ok {
		return false
	}

	// FractionLost は直近区間の損失率を 1/256 単位で表す。
	const threshold = 3
	for _, block := range report.Reports {
		if block.SSRC == ssrc && block.FractionLost >= threshold {
			return true
		}
	}

	return false
}

func (b *bitrate) reduce(now time.Time) {
	const floor = 500_000
	if now.Sub(b.reduced) < time.Second || b.bps <= floor {
		return
	}

	b.bps = max(floor, b.bps-b.bps/4)
	b.reduced = now
	b.changed = now
}
