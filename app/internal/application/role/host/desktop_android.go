//go:build android

package host

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type mobile struct{ refresh bool }

func newSource() (source, string) { return &mobile{}, "VP8" }
func (m *mobile) reset()          { m.refresh = true }
func (m *mobile) keyframe()       { m.reset() }
func (m *mobile) snapshot(d capture.Display, fps int) ([]byte, time.Duration) {
	platform.Projection.SetRate(fps)
	if m.refresh {
		platform.Projection.RequestKeyframe()
		m.refresh = false
	}
	return platform.Projection.Next(d)
}

func (d *desktop) open(_ context.Context) string {
	d.close = platform.Projection.Stop
	return ""
}

func (d *desktop) activate(parent context.Context, _ capture.Layout) string {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	if !platform.Projection.Start(ctx) {
		return "Androidの画面共有とVP8の圧縮を開始できません。"
	}
	return ""
}
