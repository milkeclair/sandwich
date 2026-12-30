//go:build linux && !android && cgo

package virtual

/*
#cgo pkg-config: wayland-client xkbcommon
#include <stdlib.h>
#include "client.h"
*/
import "C"

import (
	"image"
	"math"
	"unsafe"
)

type Client struct{ ptr *C.struct_client }

func Open(name string) *Client {
	target := C.CString(name)
	defer C.free(unsafe.Pointer(target))
	p := C.client_open(target)
	if p == nil {
		return nil
	}
	return &Client{ptr: p}
}

func (c *Client) Close() {
	if c != nil && c.ptr != nil {
		C.client_close(c.ptr)
		c.ptr = nil
	}
}
func (c *Client) Active() bool { return c.ptr != nil && C.client_sync(c.ptr) != 0 }

type axis struct {
	position, extent C.int
}

func coordinate(position, extent int) (axis, bool) {
	if extent <= 0 || extent > math.MaxInt32 || position < 0 || position > math.MaxInt32 || position >= extent {
		return axis{}, false
	}

	return axis{C.int(position), C.int(extent)}, true
}

func (c *Client) Move(point, size image.Point) bool {
	x, horizontal := coordinate(point.X, size.X)
	y, vertical := coordinate(point.Y, size.Y)

	return c.ptr != nil && horizontal && vertical && C.client_move(c.ptr, x.position, y.position, x.extent, y.extent) != 0
}

func (c *Client) Button(code int32, state uint32) bool {
	if c.ptr == nil || code < 0 || state > 1 {
		return false
	}

	down := C.int(state)
	return C.client_button(c.ptr, C.int(code), down) != 0
}

func (c *Client) Key(code int32, state uint32) bool {
	if c.ptr == nil || code <= 0 || state > 1 {
		return false
	}

	symbol, down := C.uint(code), C.int(state)
	return C.client_key(c.ptr, symbol, down) != 0
}

func (c *Client) Scroll(amount float64) bool {
	const maximum = 10

	return c.ptr != nil && amount >= -maximum && amount <= maximum && amount != 0 && C.client_scroll(c.ptr, C.double(amount)) != 0
}

func (c *Client) Wheel(step int32) bool {
	return c.ptr != nil && (step == 1 || step == -1) && C.client_wheel(c.ptr, C.int(step)) != 0
}

// Delta は画面サイズで正規化せずに移動量を送る。
func (c *Client) Delta(point image.Point) bool {
	if point.X < -math.MaxInt16 || point.X > math.MaxInt16 || point.Y < -math.MaxInt16 || point.Y > math.MaxInt16 {
		return false
	}

	return c.ptr != nil && C.client_delta(c.ptr, C.int(point.X), C.int(point.Y)) != 0
}
