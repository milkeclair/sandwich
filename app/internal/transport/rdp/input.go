//go:build freerdp && cgo

package rdp

// #include "frame.h"
// #include <freerdp/input.h>
import "C"

import (
	"image"
	"math"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type controls struct {
	display uint64
	held    uint64
	keys    map[uint32]bool
	buttons uint16
	point   image.Point
}

// Input はPollと同じgoroutineで、操作側が表示した画面の世代を指定して呼ぶ。
func (client *Client) Input(generation uint64, event input.Event) error {
	if client.instance == nil || !client.connected {
		return ErrStream
	}
	ctx := client.instance.context
	C.rdp_update_lock(ctx.update)
	defer C.rdp_update_unlock(ctx.update)
	if ctx.gdi == nil {
		return ErrStream
	}
	if C.freerdp_is_active_state(ctx) == 0 {
		return nil
	}
	current, err := client.syncDisplay()
	if err != nil {
		return err
	}
	state := &client.controls
	if generation == 0 || generation != current || state.display != current {
		return nil
	}
	bounds := image.Rect(0, 0, int(ctx.gdi.width), int(ctx.gdi.height))
	if !state.send(ctx.input, bounds, event) {
		return ErrStream
	}
	return nil
}

func (state *controls) send(target *C.rdpInput, bounds image.Rectangle, event input.Event) bool {
	switch event.Kind {
	case "reset":
		return state.release(target)
	case "key":
		return state.key(target, scans[event.Code], event.Down)
	case "move", "button":
		layout := capture.Layout{{Bounds: bounds}}
		point, ok := layout.Point(0, image.Pt(event.X, event.Y))
		if !ok {
			return true
		}
		state.point = point
		if event.Kind == "move" {
			return state.mouse(target, C.PTR_FLAGS_MOVE)
		}
		return state.button(target, event.Code, event.Down)
	case "wheel":
		const step = 120
		fine := event.Code == "pixel" && event.Y != 0 && event.Y > -step && event.Y < step
		if fine || event.Y == step || event.Y == -step {
			return state.mouse(target, C.PTR_FLAGS_WHEEL|uint16(event.Y&C.WheelRotationMask))
		}
	}
	return true
}

func (state *controls) key(target *C.rdpInput, code uint32, down bool) bool {
	if code == 0 || (!down && !state.keys[code]) {
		return true
	}
	var pressed, repeat C.BOOL
	if down {
		pressed = 1
		if state.keys[code] {
			repeat = 1
		}
	}
	if C.freerdp_input_send_keyboard_event_ex(target, pressed, repeat, C.UINT32(code)) == 0 {
		return false
	}
	if down {
		if state.keys == nil {
			state.keys = make(map[uint32]bool)
		}
		state.keys[code] = true
	} else {
		delete(state.keys, code)
	}
	return true
}

func (state *controls) mouse(target *C.rdpInput, flags uint16) bool {
	x, y := state.point.X, state.point.Y
	if x < 0 || x > math.MaxUint16 || y < 0 || y > math.MaxUint16 {
		return false
	}
	horizontal, vertical := C.UINT16(x), C.UINT16(y)
	return C.freerdp_input_send_mouse_event(target, C.UINT16(flags), horizontal, vertical) != 0
}

func (state *controls) button(target *C.rdpInput, name string, down bool) bool {
	var flag uint16
	switch name {
	case "left":
		flag = C.PTR_FLAGS_BUTTON1
	case "right":
		flag = C.PTR_FLAGS_BUTTON2
	default:
		return true
	}
	if down {
		state.buttons |= flag
		return state.mouse(target, flag|C.PTR_FLAGS_DOWN)
	}
	if state.buttons&flag == 0 {
		return true
	}
	state.buttons &^= flag
	return state.mouse(target, flag)
}

func (state *controls) release(target *C.rdpInput) bool {
	for code := range state.keys {
		if !state.key(target, code, false) {
			return false
		}
	}
	return state.button(target, "left", false) && state.button(target, "right", false)
}

// 画面サイズが戻っても押下を持ち越さない。Poll後は次の入力を待たずに解除する。
func (client *Client) syncDisplay() (uint64, error) {
	ctx := client.instance.context
	current := uint64((*C.DisplayContext)(unsafe.Pointer(ctx)).generation)
	state := &client.controls
	if state.held != current {
		if !state.release(ctx.input) {
			return 0, ErrStream
		}
		state.held = current
	}
	return current, nil
}
