package host

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type bitrate struct {
	estimate *peer.Bandwidth
	changed  time.Time
	bps      int
}

func (b *bitrate) update(now time.Time, target int) {
	if b.bps == 0 {
		b.bps = targetBPS
		b.changed = now
	}

	const rise = 10
	// 輻輳後に一度に戻すと、直前まで詰まっていた経路へ再び大きな映像が流れる。
	if target < b.bps {
		b.bps = target
		b.changed = now
	} else if target > b.bps && now.Sub(b.changed) >= time.Second {
		b.bps = min(target, b.bps+b.bps/rise)
		b.changed = now
	}
}
