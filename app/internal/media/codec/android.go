//go:build android

package codec

import (
	"bytes"
	"image"
	"image/jpeg"
)

func encode(frame *image.RGBA, _ layout) []byte {
	const quality = 72

	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, frame, &jpeg.Options{Quality: quality}); err != nil {
		return nil
	}

	return encoded.Bytes()
}
