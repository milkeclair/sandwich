//go:build linux && !android && cgo

package virtual

/*
#include <stdlib.h>
#include "client.h"
*/
import "C"

import (
	"encoding/base64"
	"image"
	"unsafe"
)

const side = 32

type Cursor struct {
	Name   string
	handle *C.struct_remote_cursor
	state  *C.struct_cursor_state
	icon   string
}

func SupportsCursor() bool { return C.cursor_supported() != 0 }

func (c *Cursor) Close() {
	C.cursor_close(c.handle)
	*c = Cursor{Name: c.Name}
}

func (c *Cursor) open() {
	name := C.CString(c.Name)
	defer C.free(unsafe.Pointer(name))

	c.handle = C.cursor_open(name)
	c.state = new(C.struct_cursor_state)
}

// 許可した出力の表示完了後にだけ取得を始め、最初の通知までは手元の矢印を残す。
func (c *Cursor) Sample() (image.Point, bool, string, bool) {
	if c.state == nil {
		c.open()
	}
	if c.handle == nil {
		return image.Point{}, false, "", false
	}

	state := c.state
	serial := state.serial
	result := C.cursor_read(c.handle, state)
	if result <= 0 {
		return image.Point{}, false, "", result < 0 && serial != 0
	}

	if serial != state.serial {
		c.icon = bitmap(state)
	}

	return image.Pt(int(state.x), int(state.y)), state.visible != 0, c.icon, true
}

func bitmap(state *C.struct_cursor_state) string {
	width, height := int(state.width), int(state.height)
	if width < 1 || height < 1 || width > 256 || height > 256 {
		return ""
	}

	scale := max(width, height, side)
	const channels = 4
	const header = 2

	var data [header + side*side*channels]byte
	data[0] = hotspot(int(state.left), scale)
	data[1] = hotspot(int(state.top), scale)
	pixels := unsafe.Slice((*byte)(unsafe.Pointer(&state.rgba[0])), width*height*channels)

	for row := range side {
		for column := range side {
			srcX, srcY := column*scale/side, row*scale/side
			if srcX < width && srcY < height {
				src := (srcY*width + srcX) * channels
				dst := header + (row*side+column)*channels
				straight(data[dst:dst+channels], pixels[src:src+channels])
			}
		}
	}

	return base64.StdEncoding.EncodeToString(data[:])
}

func straight(dst, src []byte) {
	const opaque = 255
	alpha := int(src[3])
	if alpha == 0 {
		return
	}

	for index := range 3 {
		dst[index] = byte(min(opaque, int(src[index])*opaque/alpha))
	}
	dst[3] = src[3]
}

func hotspot(offset, scale int) byte { return byte(min(side-1, max(0, offset*side/scale))) }
