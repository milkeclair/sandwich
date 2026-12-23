//go:build (linux || windows || darwin) && !android && cgo && integration

package vp9

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestWide(t *testing.T) {
	var scaler Scaler

	frame := image.NewRGBA(image.Rect(0, 0, 3440, 1440))
	if got := scaler.Fit(frame, 720).Rect.Size(); got != image.Pt(1720, 720) {
		t.Fatal(got)
	}
}

func TestPortrait(t *testing.T) {
	var scaler Scaler

	frame := image.NewRGBA(image.Rect(0, 0, 1080, 1920))
	if got := scaler.Fit(frame, 720).Rect.Size(); got != image.Pt(720, 1280) {
		t.Fatal(got)
	}
}

func TestSmall(t *testing.T) {
	var scaler Scaler

	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	if scaler.Fit(frame, 720) != frame {
		t.Fatal("小さい画面を拡大")
	}
}

func TestCrop(t *testing.T) {
	var scaler Scaler
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	region := image.Rect(20, 10, 420, 410)
	red := color.RGBA{R: 255, A: 255}
	draw.Draw(frame, region, image.NewUniform(red), image.Point{}, draw.Src)

	crop, ok := frame.SubImage(region).(*image.RGBA)
	if !ok {
		t.Fatal("RGBA画像を取得できません")
	}

	if got := scaler.Fit(crop, 200).RGBAAt(199, 199); got != red {
		t.Fatal(got)
	}
}

func TestShortBuffer(t *testing.T) {
	var scaler Scaler
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))

	frame.Pix = frame.Pix[:1]
	if scaler.Fit(frame, 240) != nil {
		t.Fatal("不完全な画面を縮小")
	}
}

func TestShortOutput(t *testing.T) {
	var scaler Scaler
	frame := image.NewRGBA(image.Rect(0, 0, 64, 48))

	first := scaler.Fit(frame, 24)
	if first == nil {
		t.Fatal("最初の縮小に失敗")
	}

	first.Pix = first.Pix[:0]

	next := scaler.Fit(frame, 24)
	if next == nil || len(next.Pix) != 32*24*4 {
		t.Fatal("再利用できない出力を作り直さなかった")
	}
}
