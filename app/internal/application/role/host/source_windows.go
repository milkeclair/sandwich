//go:build windows && amd64 && cgo

package host

import (
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

func newSource() (source, string) { return &vp9Source{native: &platform.Desktop{}}, "VP9" }

type hardware struct {
	desktop platform.Desktop
	key     bool
}

func (v *video) selectEncoder(screens capture.Layout) error {
	if v.acceptsAV1() && platform.SupportsAV1(screens) {
		return v.useAV1(&hardware{key: true})
	}
	return nil
}

func (h *hardware) reset()    { h.desktop.Close(); h.key = true }
func (h *hardware) keyframe() { h.key = true }

func (h *hardware) snapshot(display capture.Display, options captureOptions) ([]byte, time.Duration) {
	size := options.size
	original := display.Bounds.Size()
	size.original = min(original.X, original.Y)
	pixels := fit(original, size.limit)
	// AV1の4:2:0入力は色差サンプルが縦横2画素で一組になる。
	size.pixels = image.Pt(pixels.X&^1, pixels.Y&^1)
	before := time.Now()
	if !h.desktop.Acquire(display, size.pixels, options.fps) {
		return nil, 0
	}
	start := time.Now()
	if options.measured != nil {
		options.measured.capture = start.Sub(before)
		options.measured.convert = 0
	}
	data := h.desktop.Encode(options.bps, h.key)
	h.key = false
	return data, time.Since(start)
}
