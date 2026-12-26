//go:build (windows && amd64) || (darwin && !ios && cgo)

package platform

import (
	"image"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestFrameReuse(t *testing.T) {
	var source reader
	display := capture.Display{ID: 1, Bounds: image.Rect(-1920, 0, 0, 1080)}
	first := source.destination(display)

	if source.destination(display) != first {
		t.Fatal("同じモニターの画像領域を毎回確保しています")
	}
}

func TestFrameSwitch(t *testing.T) {
	var source reader
	display := capture.Display{ID: 1, Bounds: image.Rect(0, 0, 640, 480)}
	first := source.destination(display)
	display.ID++

	if source.destination(display) == first {
		t.Fatal("同じ大きさの別モニターへ前の画像を引き継ぎました")
	}
}

func TestFrameResize(t *testing.T) {
	var source reader
	display := capture.Display{ID: 1, Bounds: image.Rect(0, 0, 640, 480)}
	source.destination(display)
	display.Bounds = image.Rect(-480, 0, 0, 640)

	if got := source.destination(display).Rect; got != image.Rect(0, 0, 480, 640) {
		t.Fatal(got)
	}
}

func TestSeparateFrames(t *testing.T) {
	var first, second reader
	display := capture.Display{ID: 1, Bounds: image.Rect(0, 0, 640, 480)}

	if first.destination(display) == second.destination(display) {
		t.Fatal("別の配信と画像領域を共有しました")
	}
}
