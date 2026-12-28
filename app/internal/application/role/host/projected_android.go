//go:build android && cgo

package host

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type projected struct {
	vp9Source
	sent      time.Time
	requested time.Time
}

func (p *projected) keyframe() {
	p.sent = time.Time{}
	p.vp9Source.keyframe()
}

func (p *projected) reset() {
	p.sent = time.Time{}
	p.requested = time.Time{}
	p.vp9Source.reset()
}

func (p *projected) snapshot(display capture.Display, options captureOptions) ([]byte, time.Duration) {
	const refresh = 400 * time.Millisecond
	stream := &platform.Projection
	original := display.Bounds.Size()
	target := fit(original, options.size.limit)

	if !stream.Request(target) {
		return nil, 0
	}

	ready, changed := stream.Available()
	if !ready {
		return p.pendingFrame(), 0
	}

	if !changed && time.Since(p.sent) < refresh {
		return []byte{}, 0
	}

	encoded, elapsed := p.vp9Source.snapshot(display, options)
	options.size.original = min(original.X, original.Y)
	p.sent = time.Now()
	p.requested = time.Time{}

	return encoded, elapsed
}

func (p *projected) pendingFrame() []byte {
	const timeout = 3 * time.Second

	if p.requested.IsZero() {
		p.requested = time.Now()
	}

	if time.Since(p.requested) > timeout {
		return nil
	}

	return []byte{}
}
