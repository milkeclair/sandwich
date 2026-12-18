//go:build cgo && (windows || linux || (darwin && !ios))

package host

import (
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/media/vp9"
)

type vp9Source struct {
	frame   func(capture.Display) *image.RGBA
	encoder vp9.Encoder
}

func newSource() (source, string) { return &vp9Source{frame: platform.Frame}, "VP9" }
func (s *vp9Source) reset()       { s.encoder.Close() }
func (s *vp9Source) keyframe()    { s.encoder.RequestKeyframe() }
func (s *vp9Source) snapshot(m capture.Display, fps int) ([]byte, time.Duration) {
	frame := s.frame(m)
	start := time.Now()
	data := s.encoder.Encode(frame, fps)
	return data, time.Since(start)
}
