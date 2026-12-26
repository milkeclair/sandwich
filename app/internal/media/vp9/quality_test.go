//go:build (linux || windows || darwin) && !android && cgo && integration

package vp9

import (
	"image"
	"testing"
)

func TestHighRate(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1280, 720))

	if len(encoder.Encode(frame, 60)) == 0 {
		t.Fatal("開始できない")
	}

	if len(encoder.Compress(frame, Options{FPS: 60, Kbps: 50000})) == 0 {
		t.Fatal("50Mbpsへ変更できない")
	}
}

func TestExcessRate(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))

	if encoder.Compress(frame, Options{FPS: 30, Kbps: 50001}) != nil {
		t.Fatal("上限外の目標を受理した")
	}
}
