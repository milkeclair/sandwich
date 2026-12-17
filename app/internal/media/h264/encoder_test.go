//go:build (windows || (darwin && !ios)) && cgo && integration

package h264

import (
	"bytes"
	"image"
	"testing"
)

func TestVideo(t *testing.T) {
	var e Encoder
	defer e.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	first := e.Encode(frame)
	if len(first) < 5 || !bytes.HasPrefix(first, []byte{0, 0, 0, 1}) || first[4]&31 != 7 {
		t.Fatalf("SPSなし %x", first[:min(len(first), 8)])
	}
	next := e.Encode(frame)
	if len(next) == 0 {
		t.Fatal("2枚目なし")
	}
	t.Log(len(first), len(next))
}
