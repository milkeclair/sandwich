//go:build (windows && amd64) || (darwin && !ios && cgo)

package platform

import (
	"image"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

type reader struct {
	display capture.Display
	buffer  *image.RGBA
}

// NewReader は配信ごとに作る。画像は次の取得までに圧縮を終える。
func NewReader() func(capture.Display) *image.RGBA {
	return new(reader).frame
}

func (r *reader) destination(display capture.Display) *image.RGBA {
	if r.buffer == nil || r.display != display {
		r.display = display
		r.buffer = image.NewRGBA(image.Rectangle{Max: display.Bounds.Size()})
	}

	return r.buffer
}
