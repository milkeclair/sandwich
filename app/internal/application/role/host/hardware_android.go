//go:build android && cgo

package host

import (
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/capture/projection"
)

type hardware struct{ last time.Time }

func hardwareSource(screens capture.Layout) source {
	if len(screens) != 1 {
		return nil
	}

	format := projection.Format{Size: screens[0].Bounds.Size(), FPS: normalFPS, BPS: targetBPS}
	if !platform.Projection.SelectAV1(format) {
		return nil
	}

	return &hardware{}
}

func (h *hardware) reset() { h.last = time.Time{}; platform.Projection.Refresh() }

func (h *hardware) keyframe() { platform.Projection.Refresh() }

func (h *hardware) snapshot(display capture.Display, options captureOptions) ([]byte, time.Duration) {
	original := display.Bounds.Size()
	size := options.size
	size.original = min(original.X, original.Y)
	target := fit(original, size.limit)
	size.pixels = image.Pt(target.X&^1, target.Y&^1)
	start := time.Now()
	payload := platform.Projection.Encoded(projection.Format{Size: size.pixels, FPS: options.fps, BPS: options.bps})

	if len(payload) > 0 || h.last.IsZero() {
		h.last = start
	}

	const timeout = 4 * time.Second

	if start.Sub(h.last) > timeout {
		return nil, 0
	}

	return payload, time.Since(start)
}
