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

func valid(frame *image.RGBA) bool {
	if frame == nil {
		return false
	}
	size := frame.Rect.Size()
	const pixelBytes = 4
	return size.X >= 1 && size.Y >= 1 && size.X <= 8192 && size.Y <= 8192 &&
		frame.Stride >= pixelBytes*size.X && frame.Stride <= 1<<26 &&
		int64(frame.Stride)*int64(size.Y-1)+int64(pixelBytes*size.X) <= int64(len(frame.Pix))
}

// Scaler の出力は次の縮小まで有効。
type Scaler struct{ buffer *image.RGBA }

// Fit は画面の向きにかかわらず短辺を上限に合わせる。原寸は0。
func (s *Scaler) Fit(frame *image.RGBA, limit int) *image.RGBA {
	if limit < 0 || !valid(frame) {
		return nil
	}
	size := frame.Rect.Size()
	short := min(size.X, size.Y)
	if limit == 0 || short <= limit {
		return frame
	}
	width, height := (size.X*limit+short/2)/short, (size.Y*limit+short/2)/short
	if !valid(s.buffer) || s.buffer.Rect.Size() != image.Pt(width, height) {
		s.buffer = image.NewRGBA(image.Rect(0, 0, width, height))
	}
	dst := s.buffer
	// 各チャンネルを独立して補間するため、RGBAのまま渡せる。
	if C.ARGBScale((*C.uint8_t)(unsafe.Pointer(&frame.Pix[0])), C.int(frame.Stride), C.int(size.X), C.int(size.Y),
		(*C.uint8_t)(unsafe.Pointer(&dst.Pix[0])), C.int(dst.Stride), C.int(width), C.int(height), C.kFilterBilinear) != 0 {
		return nil
	}
	return dst
}
