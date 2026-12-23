//go:build freerdp && cgo

package rdp

// #include "frame.h"
import "C"

import (
	"image"
	"math"
	"unsafe"
)

// Screen は同じ大きさに戻る場合も、変更前の入力を区別する。
type Screen struct {
	*image.RGBA
	Generation uint64
}

// Frame は描画が更新された場合だけ、次回の描画や切断後にも使える画像を返す。
func (client *Client) Frame() *Screen {
	if client.instance == nil || !client.connected {
		return nil
	}
	ctx := client.instance.context
	C.rdp_update_lock(ctx.update)
	defer C.rdp_update_unlock(ctx.update)
	frame := C.take_frame(ctx)
	if frame == nil {
		return nil
	}
	stride, height := int(frame.stride), int(frame.height)
	size := stride * height
	if size <= 0 || size > math.MaxInt32 {
		return nil
	}
	length := C.int(size)
	pixels := C.GoBytes(unsafe.Pointer(frame.primary_buffer), length)
	rgba := &image.RGBA{Pix: pixels, Stride: stride, Rect: image.Rect(0, 0, int(frame.width), height)}
	generation := uint64((*C.DisplayContext)(unsafe.Pointer(ctx)).generation)
	client.controls.display = generation
	return &Screen{RGBA: rgba, Generation: generation}
}
