//go:build cgo && (windows || linux || (darwin && !ios))

package vp9

/*
#include <libyuv/scale_argb.h>
*/
import "C"

import (
	"image"
	"unsafe"
)

type layout struct {
	width, height, stride C.int
}

func dimensions(frame *image.RGBA) (layout, bool) {
	if frame == nil || frame.Rect.Empty() {
		return layout{}, false
	}

	width, height, stride := frame.Rect.Dx(), frame.Rect.Dy(), frame.Stride
	if width < 1 || width > 8192 || height < 1 || height > 8192 || stride < 1 || stride > 1<<26 {
		return layout{}, false
	}

	const pixelBytes = 4
	row := pixelBytes * width
	if stride < row || int64(stride)*int64(height-1)+int64(row) > int64(len(frame.Pix)) {
		return layout{}, false
	}

	return layout{C.int(width), C.int(height), C.int(stride)}, true
}

// Scaler の出力は次の縮小まで有効。
type Scaler struct{ buffer *image.RGBA }

// Fit は画面の向きにかかわらず短辺を上限に合わせる。原寸は0。
func (s *Scaler) Fit(frame *image.RGBA, limit int) *image.RGBA {
	src, valid := dimensions(frame)
	if limit < 0 || !valid {
		return nil
	}
	size := frame.Rect.Size()
	short := min(size.X, size.Y)
	if limit == 0 || short <= limit {
		return frame
	}
	width, height := (size.X*limit+short/2)/short, (size.Y*limit+short/2)/short

	out, ok := s.output(image.Rect(0, 0, width, height))
	if !ok {
		return nil
	}

	dst := s.buffer
	// 各チャンネルを独立して補間するため、RGBAのまま渡せる。
	if C.ARGBScale((*C.uint8_t)(unsafe.Pointer(&frame.Pix[0])), src.stride, src.width, src.height,
		(*C.uint8_t)(unsafe.Pointer(&dst.Pix[0])), out.stride, out.width, out.height, C.kFilterBilinear) != 0 {
		return nil
	}
	return dst
}

func (s *Scaler) output(rect image.Rectangle) (layout, bool) {
	if s.buffer != nil && s.buffer.Rect == rect {
		if current, ok := dimensions(s.buffer); ok {
			return current, true
		}
	}

	s.buffer = image.NewRGBA(rect)

	return dimensions(s.buffer)
}
