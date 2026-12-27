package platform

import (
	"image"
	"image/color"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestConsentViewportCropsAcrossMonitors(t *testing.T) {
	screens := capture.Layout{
		{ID: 1, Bounds: image.Rect(-2, 3, 0, 5)},
		{ID: 2, Bounds: image.Rect(0, 3, 2, 5)},
		{ID: 3, Bounds: image.Rect(2, 3, 4, 5)},
	}

	region := cropConsentFrame(image.Rect(-1, 3, 1, 4), screens, func(i int, screen capture.Display) *image.RGBA {
		if i > 1 {
			t.Fatal("read an unrelated monitor")
		}

		frame := image.NewRGBA(image.Rectangle{Max: screen.Bounds.Size()})
		frame.SetRGBA(0, 0, color.RGBA{B: uint8(i + 1), A: 255})
		frame.SetRGBA(1, 0, color.RGBA{B: uint8(i + 11), A: 255})

		return frame
	})
	if region == nil || region.Rect != image.Rect(0, 0, 2, 1) || region.RGBAAt(0, 0).B != 11 || region.RGBAAt(1, 0).B != 2 {
		t.Fatal("did not preserve the visible intersection in physical coordinates")
	}
}

func TestConsentViewportRejectsAnIncompleteFrame(t *testing.T) {
	screen := capture.Display{ID: 1, Bounds: image.Rect(0, 0, 2, 2)}
	if result := cropConsentFrame(screen.Bounds, capture.Layout{screen}, func(int, capture.Display) *image.RGBA {
		return image.NewRGBA(image.Rect(0, 0, 1, 2))
	}); result != nil {
		t.Fatal("forwarded a capture with stale display dimensions")
	}
}
