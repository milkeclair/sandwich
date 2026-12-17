//go:build android

package host

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type mobile struct{}

func newSource() (source, string)                                 { return mobile{}, "VP8" }
func (mobile) reset()                                             {}
func (mobile) snapshot(d capture.Display) ([]byte, time.Duration) { return platform.Projection.Next(d) }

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
