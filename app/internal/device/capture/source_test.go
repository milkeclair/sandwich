package capture

import (
	"image"
	"testing"
)

var screens = Layout{{ID: 1, Bounds: image.Rect(0, 0, 1920, 1080)}, {ID: 2, Bounds: image.Rect(-1920, 0, 0, 1080)}, {ID: 3, Bounds: image.Rect(0, -1440, 2560, 0)}, {ID: 4, Bounds: image.Rect(2560, 0, 4480, 1080)}}

func TestLeft(t *testing.T) {
	p, ok := screens.Point(1, image.Pt(65535, 65535))
	if !ok || p != image.Pt(-1, 1079) {
		t.Fatal(p)
	}
}

func TestAbove(t *testing.T) {
	p, ok := screens.Point(2, image.Pt(0, 0))
	if !ok || p != image.Pt(0, -1440) {
		t.Fatal(p)
	}
}

func TestFourth(t *testing.T) {
	p, ok := screens.Point(3, image.Pt(32768, 32768))
	if !ok || p != image.Pt(3520, 540) {
		t.Fatal(p)
	}
}

func TestUnknown(t *testing.T) {
	if _, ok := screens.Point(4, image.Pt(0, 0)); ok {
		t.Fatal("存在しない画面")
	}
}

func TestOutside(t *testing.T) {
	if _, ok := screens.Point(1, image.Pt(-1, 0)); ok {
		t.Fatal("範囲外")
	}
}
