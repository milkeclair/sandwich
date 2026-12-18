//go:build linux && !android && cgo

package host

import (
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/media/vp8"
)

type vp8Source struct {
	frame   func(capture.Display) *image.RGBA
	encoder vp8.Encoder
}

func newSource() (source, string) { return &vp8Source{frame: platform.Frame}, "VP8" }
func (s *vp8Source) reset()       { s.encoder.Close() }
func (s *vp8Source) keyframe()    { s.encoder.RequestKeyframe() }
func (s *vp8Source) snapshot(m capture.Display, fps int) ([]byte, time.Duration) {
	frame := s.frame(m)
	start := time.Now()
	data := s.encoder.Encode(frame, fps)
	return data, time.Since(start)
}
