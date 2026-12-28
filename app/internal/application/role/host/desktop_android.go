//go:build android

package host

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

func (d *desktop) open(_ context.Context) string {
	video := &projected{}
	video.frame = platform.NewReader()
	d.close = platform.Projection.Stop
	d.video = video

	return ""
}

func (d *desktop) activate(parent context.Context, _ capture.Layout) string {
	const projectionTimeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(parent, projectionTimeout)
	defer cancel()

	if !platform.Projection.Start(ctx) {
		return "Androidの画面取得を開始できません。"
	}

	return ""
}
