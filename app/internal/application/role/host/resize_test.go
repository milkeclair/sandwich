//go:build cgo && integration && (windows || darwin || linux) && !android

package host

import (
	"image"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/rtp/codecs/vp9"
)

func TestResizeFrame(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	source := vp9Source{frame: func(capture.Display) *image.RGBA { return frame }}
	defer source.reset()

	size := resolution{}
	if encoded, _ := source.snapshot(capture.Display{}, captureOptions{fps: 60, bps: targetBPS, size: &size, measured: nil}); len(encoded) == 0 {
		t.Fatal("初期映像が空")
	}

	size.limit = 720
	encoded, _ := source.snapshot(capture.Display{}, captureOptions{fps: 60, bps: targetBPS, size: &size, measured: nil})

	var header vp9.Header
	if header.Unmarshal(encoded) != nil || header.NonKeyFrame || header.FrameSize == nil {
		t.Fatal("切り替え直後にキーフレームなし")
	}

	got := image.Pt(int(header.FrameSize.FrameWidthMinus1)+1, int(header.FrameSize.FrameHeightMinus1)+1)
	if got != image.Pt(1280, 720) || got != size.pixels {
		t.Fatal(got, size.pixels)
	}
}
