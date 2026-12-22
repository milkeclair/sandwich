//go:build linux && !android && cgo

package virtual

/*
#cgo pkg-config: wayland-client xkbcommon
#include <stdlib.h>
#include "client.h"
*/
import "C"
import "unsafe"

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
func (c *Client) Move(x, y, w, h int) bool {
	return c.ptr != nil && x >= 0 && y >= 0 && x < w && y < h && C.client_move(c.ptr, C.int(x), C.int(y), C.int(w), C.int(h)) != 0
}

func (c *Client) Button(code int32, state uint32) bool {
	return c.ptr != nil && C.client_button(c.ptr, C.int(code), C.int(state)) != 0
}

func (c *Client) Key(code int32, state uint32) bool {
	return c.ptr != nil && C.client_key(c.ptr, C.uint(code), C.int(state)) != 0
}

func (c *Client) Wheel(step int) bool { return c.ptr != nil && C.client_wheel(c.ptr, C.int(step)) != 0 }
