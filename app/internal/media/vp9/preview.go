//go:build (linux || windows || darwin) && !android && cgo && integration

package vp9

/*
#include <vpx/vpx_encoder.h>
*/
import "C"

import "unsafe"

// 圧縮前の画像では差分の省略を検出できないため、libvpx が再構成した輝度を読む。
func (e *Encoder) luma(x, y int) int {
	frame := C.vpx_codec_get_preview_frame(&e.codec.codec)
	if frame == nil || x < 0 || y < 0 || x >= int(frame.d_w) || y >= int(frame.d_h) {
		return -1
	}
	offset := y*int(frame.stride[0]) + x
	return int(*(*byte)(unsafe.Add(unsafe.Pointer(frame.planes[0]), offset)))
}
