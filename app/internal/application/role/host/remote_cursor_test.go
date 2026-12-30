package host

import (
	"image"
	"testing"
)

func TestScaledCursor(t *testing.T) {
	view := displays()
	view.Layout[0].Portal.Desktop = image.Rect(-1280, 0, 0, 720)

	current := view.remoteCursor(pointerImage{position: image.Pt(1279, 719), visible: true, icon: "shape"})
	if current.sample.X != 65535 || current.sample.Y != 65535 || current.icon != "shape" {
		t.Fatal(current)
	}
}

func TestLeaveOutput(t *testing.T) {
	view := displays()
	view.Layout[0].Portal.Desktop = image.Rect(0, 0, 1280, 720)

	current := view.remoteCursor(pointerImage{position: image.Pt(-1, 300), visible: true, icon: "private"})
	if current.sample.Cursor || current.icon != "" {
		t.Fatal("表示対象以外のカーソルを送信した")
	}
}
