//go:build linux && !android && cgo

package host

import (
	"image"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestPortalRequired(t *testing.T) {
	var stream pipe
	if stream.accelerate(capture.Layout{{Bounds: image.Rect(0, 0, 1280, 720)}}) != nil {
		t.Fatal("共有を許可したセッションがない状態で圧縮を開始")
	}
}

func TestChromaSize(t *testing.T) {
	if evenSize(image.Pt(1281, 721)) != image.Pt(1280, 720) {
		t.Fatal("色差の境界を超えて読み取り")
	}
}
