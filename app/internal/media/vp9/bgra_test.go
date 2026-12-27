//go:build cgo && integration && (windows || linux || darwin) && !android

package vp9

import (
	"bytes"
	"image"
	"testing"
)

func TestBGRA(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(0, 0, 320, 180))

	bgra := image.NewRGBA(rgba.Rect)
	for i := 0; i < len(rgba.Pix); i += 4 {
		rgba.Pix[i], rgba.Pix[i+2], rgba.Pix[i+3] = 255, 32, 255
		bgra.Pix[i], bgra.Pix[i+2] = 32, 255
	}

	var first, second Encoder
	defer first.Close()
	defer second.Close()
	opts := Options{FPS: 60, Kbps: 4000}
	expected := first.Compress(rgba, opts)

	opts.BGRA = true
	if actual := second.Compress(bgra, opts); len(expected) == 0 || !bytes.Equal(actual, expected) {
		t.Fatal("BGRAの直接変換で色が変わりました")
	}
}
