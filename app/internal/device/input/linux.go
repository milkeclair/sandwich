//go:build linux && !android && cgo

package input

/*
#cgo pkg-config: x11 xtst gio-2.0
#include <X11/Xlib.h>
#include <X11/keysym.h>
#include <X11/extensions/XTest.h>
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

static int ready(Display *d) {
    int a,b,c,e;
    char map[32];
    KeyCode stop=XKeysymToKeycode(d,XK_F12);
    if (!stop || !XTestQueryExtension(d,&a,&b,&c,&e)) return 0;
    XQueryKeymap(d,map);
    return !(map[stop/8] & (1<<(stop%8)));
}
static int focused(Display *d,int *x,int *y,int *w,int *h) {
    Window win,child,root=DefaultRootWindow(d);
    int revert;
    XGetInputFocus(d,&win,&revert);
    if (win==None || win==PointerRoot || win==root) return 0;
    XWindowAttributes attr;
    if (!XGetWindowAttributes(d,win,&attr) || attr.map_state!=IsViewable) return 0;
    *w=attr.width;
    *h=attr.height;
    return XTranslateCoordinates(d,win,root,0,0,x,y,&child);
}
*/
import "C"

import (
	"image"
	"os"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input/virtual"
	"github.com/milkeclair/sandwich/app/internal/device/portal"
)

type desktop struct {
	display *C.Display
	keys    map[C.uint]bool
	buttons map[C.uint]bool
}

func newDevice() device { return &desktop{keys: make(map[C.uint]bool), buttons: make(map[C.uint]bool)} }

func (d *desktop) safe() bool {
	if os.Getenv("XDG_SESSION_TYPE") != "x11" || os.Getenv("WAYLAND_DISPLAY") != "" || C.unlocked() == 0 {
		return false
	}
	if d.display == nil {
		d.display = C.XOpenDisplay(nil)
	}
	if d.display == nil {
		return false
	}
	if C.ready(d.display) == 0 {
		d.release()
		return false
	}
	return true
}

func (d *desktop) foreground() uint32 {
	var x, y, w, h C.int
	if d.display == nil || C.focused(d.display, &x, &y, &w, &h) == 0 {
		return 0
	}
	window := image.Rect(int(x), int(y), int(x+w), int(y+h))
	var id uint32
	largest := 0
	for _, m := range platform.Screens() {
		r := window.Intersect(m.Bounds)
		if area := r.Dx() * r.Dy(); area > largest {
			largest, id = area, m.ID
		}
	}
	return id
}

var symbols = map[string]C.KeySym{
	"ShiftLeft": C.XK_Shift_L, "ShiftRight": C.XK_Shift_R, "ControlLeft": C.XK_Control_L, "ControlRight": C.XK_Control_R,
	"ArrowUp": C.XK_Up, "ArrowDown": C.XK_Down, "ArrowLeft": C.XK_Left, "ArrowRight": C.XK_Right,
	"Enter": C.XK_Return, "Escape": C.XK_Escape, "Space": C.XK_space, "Backspace": C.XK_BackSpace,
	"Tab": C.XK_Tab, "Delete": C.XK_Delete, "Home": C.XK_Home, "End": C.XK_End, "PageUp": C.XK_Page_Up, "PageDown": C.XK_Page_Down,
	"Comma": C.XK_comma, "Period": C.XK_period, "Slash": C.XK_slash, "Minus": C.XK_minus, "Equal": C.XK_equal,
}

func symbol(code string) C.KeySym {
	if len(code) == 4 && strings.HasPrefix(code, "Key") && code[3] >= 'A' && code[3] <= 'Z' {
		return C.KeySym(code[3] + 32)
	}
	if len(code) == 6 && strings.HasPrefix(code, "Digit") && code[5] >= '0' && code[5] <= '9' {
		return C.KeySym(code[5])
	}
	return symbols[code]
}

func (d *desktop) apply(e Event) bool {
	display := d.display
	if display == nil {
		return false
	}
	defer C.XFlush(display)
	var down C.int
	if e.Down {
		down = 1
	}
	switch e.Kind {
	case "move":
		return C.XTestFakeMotionEvent(display, -1, C.int(e.X), C.int(e.Y), 0) != 0
	case "key":
		s := symbol(e.Code)
		if s == 0 {
			return true
		}
		k := C.uint(C.XKeysymToKeycode(display, s))
		if k == 0 || (!e.Down && !d.keys[k]) {
			return true
		}
		if C.XTestFakeKeyEvent(display, k, down, 0) == 0 {
			return false
		}
		d.keys[k] = e.Down
	case "button":
		var b C.uint
		switch e.Code {
		case "left":
			b = 1
		case "right":
			b = 3
		default:
			return false
		}
		if !e.Down && !d.buttons[b] {
			return true
		}
		if C.XTestFakeButtonEvent(display, b, down, 0) == 0 {
			return false
		}
		d.buttons[b] = e.Down
	case "wheel":
		var b C.uint
		switch e.Y {
		case 120:
			b = 4
		case -120:
			b = 5
		default:
			return false
		}
		return C.XTestFakeButtonEvent(display, b, 1, 0) != 0 && C.XTestFakeButtonEvent(display, b, 0, 0) != 0
	default:
		return false
	}
	return true
}

func (d *desktop) release() {
	if d.display == nil {
		return
	}
	for k, held := range d.keys {
		if held {
			C.XTestFakeKeyEvent(d.display, k, 0, 0)
		}
	}
	for b, held := range d.buttons {
		if held {
			C.XTestFakeButtonEvent(d.display, b, 0, 0)
		}
	}
	clear(d.keys)
	clear(d.buttons)
	C.XCloseDisplay(d.display)
	d.display = nil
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
func (d *wayland) key(k int32, state uint32) bool {
	if d.native != nil {
		client := d.native[d.focus]
		return client != nil && client.Key(k, state)
	}
	return d.session.Notify("KeyboardKeysym", k, state)
}
func (d *wayland) button(b int32, state uint32) bool {
	if d.native != nil {
		client := d.native[d.pointer]
		return client != nil && client.Button(b, state)
	}
	return d.session.Notify("PointerButton", b, state)
}
func (d *wayland) foreground() uint32 { return d.focus }
func (d *wayland) apply(e Event) bool {
	var state uint32
	if e.Down {
		state = 1
	}
	switch e.Kind {
	case "move":
		d.pointer = e.Monitor
		if d.native != nil {
			size := d.bounds[e.Monitor]
			client := d.native[e.Monitor]
			return client != nil && client.Move(e.X, e.Y, size.X, size.Y)
		}
		return d.session.Notify("PointerMotionAbsolute", e.Monitor, float64(e.X), float64(e.Y))
	case "wheel":
		if d.pointer != e.Monitor {
			return true
		}
		if e.Y != 120 && e.Y != -120 {
			return false
		}
		if d.native != nil {
			client := d.native[e.Monitor]
			return client != nil && client.Wheel(-e.Y/120)
		}
		return d.session.Notify("PointerAxisDiscrete", uint32(0), int32(-e.Y/120))
	case "button":
		b := int32(0x110)
		if e.Code == "right" {
			b++
		} else if e.Code != "left" {
			return false
		}
		if !e.Down && !d.buttons[b] {
			return true
		}
		d.buttons[b] = e.Down
		if !d.button(b, state) {
			return false
		}
		if e.Down {
			d.focus = e.Monitor
		}
		return true
	case "key":
		k := int32(symbol(e.Code))
		if k == 0 || !e.Down && !d.keys[k] {
			return true
		}
		d.keys[k] = e.Down
		return d.key(k, state)
	}
	return false
}

func (d *wayland) release() {
	for k, down := range d.keys {
		if down && !d.key(k, 0) {
			break
		}
	}
	for b, down := range d.buttons {
		if down && !d.button(b, 0) {
			break
		}
	}
	d.focus = 0
	d.pointer = 0
	clear(d.keys)
	clear(d.buttons)
}
