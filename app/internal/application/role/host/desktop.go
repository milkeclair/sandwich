//go:build (!linux || !cgo) && !android

package host

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func (d *desktop) open(_ context.Context) string { return "" }

func (d *desktop) activate(ctx context.Context, _ capture.Layout) string {
	if ctx.Err() != nil {
		return end
	}

	return ""
}
