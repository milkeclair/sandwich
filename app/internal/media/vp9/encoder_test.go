//go:build (linux || windows || darwin) && !android && cgo && integration

package vp9

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
	"time"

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

func TestMovingSquare(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	draw.Draw(frame, frame.Bounds(), image.Black, image.Point{}, draw.Src)

	for index := range 32 {
		// 同じ背景を数フレーム送った後の小さな移動で更新が遅れることがある。
		left := (index / 4 % 2) * 32
		draw.Draw(frame, image.Rect(0, 0, 64, 32), image.Black, image.Point{}, draw.Src)
		draw.Draw(frame, image.Rect(left, 0, left+32, 32), image.White, image.Point{}, draw.Src)

		if len(encoder.Encode(frame, 30)) == 0 {
			t.Fatal("移動中の画面を圧縮できません")
		}

		if value := encoder.luma(left+16, 16); value < 128 {
			t.Fatalf("%d枚目の移動先が白くありません（輝度%d）", index+1, value)
		}
	}
}

func TestColorSpace(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 360))
	packet := encoder.Encode(frame, 30)

	var header vp9.Header
	if err := header.Unmarshal(packet); err != nil {
		t.Fatal(err)
	}

	const bt601 = 1

	config := header.ColorConfig
	if config == nil || config.ColorSpace != bt601 || config.ColorRange {
		t.Fatalf("I420 の BT.601 限定レンジと異なる色設定です。%+v", config)
	}
}

func TestMeasuredFrame(t *testing.T) {
	var plain, measured Encoder
	defer plain.Close()
	defer measured.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	// 短い変換は時計の分解能によって0になるため、未計測は負の値で区別する。
	conversion := -time.Nanosecond

	encoded := measured.Compress(frame, Options{FPS: 60, Kbps: 4000, Conversion: &conversion})
	if conversion < 0 {
		t.Fatal("色変換の所要時間が記録されていません")
	}

	if len(encoded) == 0 {
		t.Fatal("計測時のVP9出力が空です")
	}

	if !bytes.Equal(encoded, plain.Encode(frame, 60)) {
		t.Fatal("色変換の計測で映像が変わった")
	}
}

func TestChangeBitrate(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()

	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	if len(encoder.Encode(frame, 60)) == 0 {
		t.Fatal("開始できない")
	}

	packet := encoder.Compress(frame, Options{FPS: 60, Kbps: 500, Conversion: nil})

	var header vp9.Header
	if header.Unmarshal(packet) != nil || !header.NonKeyFrame {
		t.Fatal("帯域変更で差分の参照が失われた")
	}
}

func TestInvalidBitrate(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()

	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	if encoder.Compress(frame, Options{FPS: 30, Kbps: -1, Conversion: nil}) != nil {
		t.Fatal("不正な目標値で圧縮した")
	}
}
