//go:build android

package codec

import (
	"bytes"
	"image"
	"image/jpeg"
)

func encode(p []byte, w, h, stride int) []byte {
	frame := image.RGBA{Pix: p, Stride: stride, Rect: image.Rect(0, 0, w, h)}
	var data bytes.Buffer
	if err := jpeg.Encode(&data, &frame, &jpeg.Options{Quality: 72}); err != nil {
		return nil
	}
	return data.Bytes()
}
