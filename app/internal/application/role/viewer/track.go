package viewer

import (
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
)

type videoTrack struct {
	ssrc      webrtc.SSRC
	mu        sync.Mutex
	received  uint64
	dropped   uint64
	requested time.Time
	emitted   uint64
	delay     time.Duration
}

// パケット欠落と画面側の復号待ちが重なっても、同じトラックに要求を連発しない。
func (c *videoTrack) reserveRefresh(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if now.Sub(c.requested) < refreshInterval {
		return false
	}

	c.requested = now

	return true
}

func (c *videoTrack) record(drop bool, started time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.received++
	if drop {
		c.dropped++
	} else if !started.IsZero() {
		c.emitted++
		c.delay += time.Since(started)
	}
}

func (c *videoTrack) report(stats map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	stats["framesReceived"], stats["framesDropped"] = c.received, c.dropped
	stats["jitterBufferEmittedCount"] = c.emitted
	stats["jitterBufferDelay"] = c.delay.Seconds()
}
