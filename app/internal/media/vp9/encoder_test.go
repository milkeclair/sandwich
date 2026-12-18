//go:build (linux || windows || darwin) && !android && cgo && integration

package vp9

import (
	"image"
	"testing"

	"github.com/pion/rtp/codecs/vp9"
)

func TestSwitch(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	check := func() {
		t.Helper()
		packet := encoder.Encode(frame, 30)
		var header vp9.Header
		if header.Unmarshal(packet) != nil || header.NonKeyFrame || header.Profile != 0 || header.FrameSize == nil {
			t.Fatal("VP9キーフレームなし")
		}
		if header.FrameSize.FrameWidthMinus1 != 1279 || header.FrameSize.FrameHeightMinus1 != 799 {
			t.Fatal("画面の寸法が不一致")
		}
	}
	check()
	encoder.Close()
	check()
}

func TestTruncated(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	frame.Pix = frame.Pix[:32]
	if encoder.Encode(frame, 30) != nil {
		t.Fatal("不完全な画像を圧縮")
	}
}

func TestKeyframe(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 641, 481))
	if len(encoder.Encode(frame, 60)) == 0 {
		t.Fatal("60fpsで開始できません")
	}
	encoder.RequestKeyframe()
	packet := encoder.Encode(frame, 60)
	var h vp9.Header
	if h.Unmarshal(packet) != nil || h.NonKeyFrame || h.ShowExistingFrame {
		t.Fatal("復帰要求直後のキーフレームがありません")
	}
}

func TestRateSwitch(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	if len(encoder.Encode(frame, 30)) == 0 {
		t.Fatal("30fpsで開始できません")
	}
	packet := encoder.Encode(frame, 60)
	var h vp9.Header
	if h.Unmarshal(packet) != nil || h.NonKeyFrame || h.ShowExistingFrame {
		t.Fatal("60fpsへの切り替え後にキーフレームがありません")
	}
}
