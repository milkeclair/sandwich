//go:build darwin && !ios && cgo

package platform

import (
	"image"
	"math"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestWidthOverflow(t *testing.T) {
	screen := capture.Display{Bounds: image.Rect(math.MinInt, 0, 0, 1)}
	if NewReader()(screen) != nil {
		t.Fatal("幅が表現できない画面を取得した")
	}
}

func TestHeightOverflow(t *testing.T) {
	screen := capture.Display{Bounds: image.Rect(0, math.MinInt, 1, 0)}
	if NewReader()(screen) != nil {
		t.Fatal("高さが表現できない画面を取得した")
	}
}
