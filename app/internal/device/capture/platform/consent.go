package platform

import (
	"image"
	"image/draw"
	"math"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func cropConsentFrame(bounds image.Rectangle, screens capture.Layout, read func(int, capture.Display) *image.RGBA) *image.RGBA {
	if !validConsentSpan(bounds.Min.X, bounds.Max.X) || !validConsentSpan(bounds.Min.Y, bounds.Max.Y) {
		return nil
	}

	var viewport *image.RGBA

	for index, screen := range screens {
		visible := screen.Bounds.Intersect(bounds)
		if visible.Empty() {
			continue
		}

		frame := read(index, screen)
		if frame == nil || frame.Rect.Size() != screen.Bounds.Size() {
			if viewport != nil {
				clear(viewport.Pix)
			}

			return nil
		}

		if viewport == nil {
			viewport = image.NewRGBA(image.Rectangle{Max: bounds.Size()})
		}

		source := visible.Min.Sub(screen.Bounds.Min).Add(frame.Rect.Min)
		draw.Draw(viewport, visible.Sub(bounds.Min), frame, source, draw.Src)
	}

	return viewport
}

func validConsentSpan(minimum, maximum int) bool {
	if minimum < math.MinInt32 || maximum > math.MaxInt32 || maximum <= minimum {
		return false
	}

	const limit = 8192

	return int64(maximum)-int64(minimum) <= limit
}
