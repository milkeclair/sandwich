//go:build windows && amd64 && cgo

package platform

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestViewportCrop(t *testing.T) {
	screens := capture.Layout{
		{ID: 1, Bounds: image.Rect(-2, 3, 0, 5)},
		{ID: 2, Bounds: image.Rect(0, 3, 2, 5)},
		{ID: 3, Bounds: image.Rect(2, 3, 4, 5)},
	}

	shades := [][2]uint8{{1, 11}, {2, 12}}

	region := cropConsentFrame(consentViewport{bounds: image.Rect(-1, 3, 1, 4), screens: screens}, func(index int, screen capture.Display) *image.RGBA {
		if index >= len(shades) {
			t.Fatal("read an unrelated monitor")
		}

		frame := image.NewRGBA(image.Rectangle{Max: screen.Bounds.Size()})
		frame.SetRGBA(0, 0, color.RGBA{B: shades[index][0], A: 255})
		frame.SetRGBA(1, 0, color.RGBA{B: shades[index][1], A: 255})

		return frame
	})
	if region == nil || region.Rect != image.Rect(0, 0, 2, 1) || region.RGBAAt(0, 0).B != 11 || region.RGBAAt(1, 0).B != 2 {
		t.Fatal("did not preserve the visible intersection in physical coordinates")
	}
}

func TestIncompleteFrame(t *testing.T) {
	screen := capture.Display{ID: 1, Bounds: image.Rect(0, 0, 2, 2)}
	if result := cropConsentFrame(consentViewport{bounds: screen.Bounds, screens: capture.Layout{screen}}, func(int, capture.Display) *image.RGBA {
		return image.NewRGBA(image.Rect(0, 0, 1, 2))
	}); result != nil {
		t.Fatal("forwarded a capture with stale display dimensions")
	}
}

func TestViewportOverflow(t *testing.T) {
	screen := capture.Display{ID: 1, Bounds: image.Rect(0, 0, 2, 2)}
	bounds := image.Rect(math.MinInt, 0, math.MaxInt, 1)

	got := cropConsentFrame(consentViewport{bounds: bounds, screens: capture.Layout{screen}}, func(int, capture.Display) *image.RGBA {
		t.Error("read display pixels for an out-of-range viewport")

		return image.NewRGBA(screen.Bounds)
	})
	if got != nil {
		t.Fatal("accepted an overflowing confirmation viewport")
	}
}
