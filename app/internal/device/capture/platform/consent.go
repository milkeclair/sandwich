package platform

import (
	"image"
	"image/draw"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func cropConsentFrame(bounds image.Rectangle, screens capture.Layout, read func(int, capture.Display) *image.RGBA) *image.RGBA {
	const limit = 8192
	if bounds.Empty() || bounds.Dx() > limit || bounds.Dy() > limit {
		return nil
	}

	var viewport *image.RGBA

	for i, screen := range screens {
		visible := screen.Bounds.Intersect(bounds)
		if visible.Empty() {
			continue
		}

		frame := read(i, screen)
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
