//go:build darwin && !ios && cgo

package input

import (
	"image"
	"testing"
)

func TestNegativeOrigin(t *testing.T) {
	bounds := image.Rect(-1920, -1080, 0, 0)
	if got := nextPoint(bounds, image.Pt(39, -132)); got != image.Pt(-1, -132) {
		t.Fatal(got)
	}
}

func TestRelativeCorner(t *testing.T) {
	bounds := image.Rect(0, 0, 1920, 1080)
	if got := nextPoint(bounds, image.Pt(-11, 1119)); got != image.Pt(0, 1079) {
		t.Fatal(got)
	}
}
