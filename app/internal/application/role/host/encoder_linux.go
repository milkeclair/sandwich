//go:build linux && !android && cgo

package host

import (
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type accelerated struct {
	pipe
	encoder platform.Encoder
	key     bool
}

func evenSize(p image.Point) image.Point { return image.Pt(p.X&^1, p.Y&^1) }

func (p pipe) accelerate(screens capture.Layout) source {
	if p.Session == nil || len(screens) == 0 {
		return nil
	}

	stream := &accelerated{pipe: p, key: true}

	for _, screen := range screens {
		profile := platform.Profile{Size: evenSize(screen.Bounds.Size()), FPS: normalFPS}
		if !stream.encoder.Open(profile, targetBPS) {
			stream.reset()

			return nil
		}
	}

	return stream
}

func (stream *accelerated) reset() { stream.encoder.Close(); stream.key = true }

func (stream *accelerated) keyframe() { stream.key = true }

func (stream *accelerated) snapshot(display capture.Display, options captureOptions) ([]byte, time.Duration) {
	start := time.Now()

	frame := stream.acquire(display, options.size)
	if frame == nil {
		return nil, 0
	}

	captured := time.Now()

	frame = stream.scaler.Fit(frame, options.size.limit)
	if frame == nil {
		return nil, 0
	}

	size := evenSize(frame.Rect.Size())
	options.size.pixels = size
	before := time.Now()

	if options.measured != nil {
		options.measured.capture = captured.Sub(start)
		options.measured.convert = before.Sub(captured)
	}

	if !stream.encoder.Open(platform.Profile{Size: size, FPS: options.fps}, options.bps) {
		return nil, 0
	}

	packet := stream.encoder.Encode(frame, platform.Quality{BPS: options.bps, Key: stream.key})
	stream.key = false

	return packet, time.Since(before)
}
