//go:build linux && !android && cgo

package input

/*
#cgo pkg-config: xkbcommon
#include <xkbcommon/xkbcommon.h>
*/
import "C"

import (
	"context"
	"image"
	"os"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input/virtual"
	"github.com/milkeclair/sandwich/app/internal/device/portal"
)

var symbols = map[string]C.xkb_keysym_t{
	"ShiftLeft": C.XKB_KEY_Shift_L, "ShiftRight": C.XKB_KEY_Shift_R, "ControlLeft": C.XKB_KEY_Control_L, "ControlRight": C.XKB_KEY_Control_R,
	"ArrowUp": C.XKB_KEY_Up, "ArrowDown": C.XKB_KEY_Down, "ArrowLeft": C.XKB_KEY_Left, "ArrowRight": C.XKB_KEY_Right,
	"Enter": C.XKB_KEY_Return, "Escape": C.XKB_KEY_Escape, "Space": C.XKB_KEY_space, "Backspace": C.XKB_KEY_BackSpace,
	"Tab": C.XKB_KEY_Tab, "Delete": C.XKB_KEY_Delete, "Home": C.XKB_KEY_Home, "End": C.XKB_KEY_End, "PageUp": C.XKB_KEY_Page_Up, "PageDown": C.XKB_KEY_Page_Down,
	"Comma": C.XKB_KEY_comma, "Period": C.XKB_KEY_period, "Slash": C.XKB_KEY_slash, "Minus": C.XKB_KEY_minus, "Equal": C.XKB_KEY_equal,
}

// CanApprove は現在のセッションで承認画面を操作できるか確認する。
func CanApprove() bool {
	if os.Getenv("XDG_SESSION_ID") == "" {
		bus, err := dbus.ConnectSystemBus()
		if err != nil {
			return false
		}
		defer func() { _ = bus.Close() }()
		return localSession(context.Background(), bus)
	}
	return CanRestore()
}

// CanRestore は仮想入力に必要なログインセッションを確認する。
func CanRestore() bool {
	bus, err := dbus.ConnectSystemBus()
	if err != nil {
		return false
	}
	defer func() { _ = bus.Close() }()
	return unlocked(context.Background(), bus)
}

func symbol(code string) C.xkb_keysym_t {
	if len(code) == 4 && strings.HasPrefix(code, "Key") && code[3] >= 'A' && code[3] <= 'Z' {
		return C.xkb_keysym_t(code[3] + ('a' - 'A'))
	}
	if len(code) == 6 && strings.HasPrefix(code, "Digit") && code[5] >= '0' && code[5] <= '9' {
		return C.xkb_keysym_t(code[5])
	}
	return symbols[code]
}

type wayland struct {
	system  *dbus.Conn
	native  map[uint32]*virtual.Client
	bounds  map[uint32]image.Point
	session *portal.Session
	focus   uint32
	pointer uint32
	keys    map[int32]bool
	buttons map[int32]bool
}

// Portal は共有中の画面に対応する入力経路と終了処理を返す。
func Portal(ctx context.Context, session *portal.Session) (*Gate, func(), string) {
	layout := session.Screens()
	if len(layout) == 0 {
		return nil, nil, noOutput
	}
	driver := &wayland{session: session, keys: make(map[int32]bool), buttons: make(map[int32]bool)}
	if len(layout) == 1 {
		driver.focus = layout[0].ID
	}
	closeDevices := func() {
		if driver.system != nil {
			_ = driver.system.Close()
		}
		for _, device := range driver.native {
			device.Close()
		}
	}
	bus, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, nil, notActive
	}
	driver.system = bus
	if _, ok := session.Output(layout[0].ID); ok {
		if reason := driver.open(ctx, layout); reason != "" {
			closeDevices()
			return nil, nil, reason
		}
	}
	return &Gate{driver: driver}, closeDevices, ""
}

func (d *wayland) open(ctx context.Context, layout capture.Layout) string {
	d.native = make(map[uint32]*virtual.Client)
	d.bounds = make(map[uint32]image.Point)
	for _, display := range layout {
		name, ok := d.session.Output(display.ID)
		if !ok || !d.active(ctx) {
			return notActive
		}
		device := virtual.Open(name)
		if device == nil {
			return noVirtual
		}
		d.native[display.ID] = device
		d.bounds[display.ID] = display.Bounds.Size()
	}
	return ""
}

func (d *wayland) safe() bool { return d.active(context.Background()) }

func (d *wayland) active(ctx context.Context) bool {
	if d.system == nil || !d.session.Active() {
		return false
	}
	if d.native != nil {
		if !unlocked(ctx, d.system) {
			return false
		}
	} else if !localSession(ctx, d.system) {
		return false
	}
	for _, device := range d.native {
		if !device.Active() {
			return false
		}
	}
	return true
}
