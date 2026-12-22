//go:build freerdp && cgo

package rdp

// #include "frame.h"
import "C"

import (
	"image"
	"unsafe"
)

// Frame は描画が更新された場合だけ、次回の描画や切断後にも使える画像を返す。
func (client *Client) Frame() *image.RGBA {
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
	pixels := C.GoBytes(unsafe.Pointer(frame.primary_buffer), C.int(stride*height))
	return &image.RGBA{Pix: pixels, Stride: stride, Rect: image.Rect(0, 0, int(frame.width), height)}
}
