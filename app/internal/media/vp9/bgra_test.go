//go:build cgo && integration && (windows || linux || darwin) && !android

package vp9

import (
	"bytes"
	"image"
	"testing"
)

func TestBGRA(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 320, 180))
	b := image.NewRGBA(a.Rect)
	for i := 0; i < len(a.Pix); i += 4 {
		a.Pix[i], a.Pix[i+2], a.Pix[i+3] = 255, 32, 255
		b.Pix[i], b.Pix[i+2] = 32, 255
	}
	var first, second Encoder
	defer first.Close()
	defer second.Close()
	opts := Options{FPS: 60, Kbps: 4000}
	expected := first.Compress(a, opts)
	opts.BGRA = true
	if actual := second.Compress(b, opts); len(expected) == 0 || !bytes.Equal(actual, expected) {
		t.Fatal("BGRAの直接変換で色が変わりました")
	}
}
