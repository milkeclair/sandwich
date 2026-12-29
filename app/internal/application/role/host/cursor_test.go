package host

import (
	"image"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

const (
	cursorVisible = true
	cursorHidden  = false
)

func cursorScreen() selection {
	return selection{Layout: capture.Layout{{Bounds: image.Rect(-1920, -1080, 0, 0)}}, Generation: 2}
}

func TestCursorOrigin(t *testing.T) {
	got := cursorScreen().cursor(image.Pt(-1920, -1080), cursorVisible)
	if got != (cursorSample{Generation: 2, Cursor: true}) {
		t.Fatal(got)
	}
}

func TestCursorCorner(t *testing.T) {
	got := cursorScreen().cursor(image.Pt(-1, -1), cursorVisible)
	if got.X != 65535 || got.Y != 65535 {
		t.Fatal(got)
	}
}

func TestCursorOutside(t *testing.T) {
	got := cursorScreen().cursor(image.Pt(20, 30), cursorVisible)
	if got != (cursorSample{Generation: 2}) {
		t.Fatal(got)
	}
}

func TestHiddenCursor(t *testing.T) {
	got := cursorScreen().cursor(image.Pt(-200, -300), cursorHidden)
	if got != (cursorSample{Generation: 2}) {
		t.Fatal(got)
	}
}
