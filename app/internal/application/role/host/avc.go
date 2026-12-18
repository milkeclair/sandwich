//go:build (windows || (darwin && !ios)) && cgo

package host

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/media/h264"
)

type avc struct{ encoder h264.Encoder }

func newSource() (source, string) { return &avc{}, "H.264" }
func (a *avc) reset()             { a.encoder.Close() }
func (a *avc) keyframe()          { a.encoder.RequestKeyframe() }
func (a *avc) snapshot(d capture.Display, fps int) ([]byte, time.Duration) {
	frame := platform.Frame(d)
	start := time.Now()
	data := a.encoder.Encode(frame, fps)
	return data, time.Since(start)
}
