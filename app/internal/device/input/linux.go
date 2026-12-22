//go:build linux && !android && cgo

package input

/*
#cgo pkg-config: xkbcommon gio-2.0
#include <xkbcommon/xkbcommon.h>
#include <gio/gio.h>

static int unlocked(void) {
    GDBusConnection *bus=g_bus_get_sync(G_BUS_TYPE_SYSTEM,NULL,NULL);
    if(!bus) return 0;
    GVariant *reply=g_dbus_connection_call_sync(bus,"org.freedesktop.login1",
        "/org/freedesktop/login1/session/self","org.freedesktop.DBus.Properties",
        "GetAll",g_variant_new("(s)","org.freedesktop.login1.Session"),
        G_VARIANT_TYPE("(a{sv})"),G_DBUS_CALL_FLAGS_NONE,250,NULL,NULL);
    g_object_unref(bus);
    if(!reply) return 0;
    GVariant *props=g_variant_get_child_value(reply,0);
    gboolean active=FALSE,locked=TRUE;
    g_variant_lookup(props,"Active","b",&active);
    g_variant_lookup(props,"LockedHint","b",&locked);
    g_variant_unref(props);
    g_variant_unref(reply);
    return active && !locked;
}

*/
import "C"

import (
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
		return C.unlocked() != 0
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
	return unlocked(bus)
}

func symbol(code string) C.xkb_keysym_t {
	if len(code) == 4 && strings.HasPrefix(code, "Key") && code[3] >= 'A' && code[3] <= 'Z' {
		return C.xkb_keysym_t(code[3] + 32)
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
func Portal(session *portal.Session, layout capture.Layout) (*Gate, func(), string) {
	if len(layout) == 0 {
		return nil, nil, noOutput
	}
	d := &wayland{session: session, keys: make(map[int32]bool), buttons: make(map[int32]bool)}
	if len(layout) == 1 {
		d.focus = layout[0].ID
	}
	closeDevices := func() {
		if d.system != nil {
			_ = d.system.Close()
		}
		for _, device := range d.native {
			device.Close()
		}
	}
	if _, ok := session.Output(layout[0].ID); ok {
		bus, err := dbus.ConnectSystemBus()
		if err != nil {
			return nil, nil, notActive
		}
		d.system = bus
		d.native = make(map[uint32]*virtual.Client)
		d.bounds = make(map[uint32]image.Point)
		for _, m := range layout {
			name, ok := session.Output(m.ID)
			if !ok || !d.safe() {
				closeDevices()
				return nil, nil, notActive
			}
			device := virtual.Open(name)
			if device == nil {
				closeDevices()
				return nil, nil, noVirtual
			}
			d.native[m.ID] = device
			d.bounds[m.ID] = m.Bounds.Size()
		}
	}
	return &Gate{driver: d}, closeDevices, ""
}
func (d *wayland) safe() bool {
	if !d.session.Active() {
		return false
	}
	if d.native != nil {
		if d.system == nil || !unlocked(d.system) {
			return false
		}
	} else if C.unlocked() == 0 {
		return false
	}
	for _, device := range d.native {
		if !device.Active() {
			return false
		}
	}
	return true
}
