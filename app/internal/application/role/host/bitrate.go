package host

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type bitrate struct {
	estimate *peer.Bandwidth
	changed  time.Time
	bps      int
	route    peer.Route
}

func (b *bitrate) update(now time.Time, target int) {
	current := b.estimate.Route()
	if current.Revision != b.route.Revision {
		b.route = current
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
	} else if target > b.bps && now.Sub(b.changed) >= b.interval(target) {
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
