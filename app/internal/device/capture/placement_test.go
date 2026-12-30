package capture

import (
	"image"
	"testing"
)

func TestLocalPoint(t *testing.T) {
	layout := Layout{{ID: 1, Bounds: image.Rect(0, 0, 1920, 1080), Portal: Portal{Desktop: image.Rect(-1280, 0, 0, 720)}}}
	if point, ok := layout.Point(0, image.Pt(65535, 65535)); !ok || point != image.Pt(1919, 1079) {
		t.Fatal(point)
	}
}
