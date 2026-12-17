//go:build windows && amd64

package input

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var (
	user         = windows.NewLazySystemDLL("user32.dll")
	send         = user.NewProc("SendInput")
	metrics      = user.NewProc("GetSystemMetrics")
	state        = user.NewProc("GetAsyncKeyState")
	desktop      = user.NewProc("OpenInputDesktop")
	closeDesktop = user.NewProc("CloseDesktop")
	desktopInfo  = user.NewProc("GetUserObjectInformationW")
	dialog       = user.NewProc("MessageBoxW")
)

type keyboard struct {
	keys    map[uint16]bool
	buttons map[uint32]bool
}

func newDevice() device {
	return &keyboard{keys: make(map[uint16]bool), buttons: make(map[uint32]bool)}
}
func (*keyboard) confirm() bool {
	title, _ := windows.UTF16PtrFromString("sandwich · 遠隔操作の確認")
	text, _ := windows.UTF16PtrFromString("画面を見ている相手に、このPCのマウスとキーボードの操作を許可しますか？\n\n信頼できる相手に限り許可してください。F12 で操作を停止できます。複数画面には対応していません。")
	result, _, _ := dialog.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x40000|0x100|0x30|4)
	return result == 6
}
func (*keyboard) safe() bool {
	monitors, _, _ := metrics.Call(80)
	stop, _, _ := state.Call(0x7b)
	if monitors != 1 || stop&0x8000 != 0 {
		return false
	}
	handle, _, _ := desktop.Call(0, 0, 1)
	if handle == 0 {
		return false
	}
	defer closeDesktop.Call(handle)
	var name [128]uint16
	var size uint32
	ok, _, _ := desktopInfo.Call(handle, 2, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&size)))
	return ok != 0 && windows.UTF16ToString(name[:]) == "Default"
}

// 64ビット版 INPUT の共用体は8バイト境界から始まる。
type packet struct {
	kind, pad uint32
	fields    [4]uint32
	extra     [2]uint64
}

func inject(p *packet) bool {
	count, _, _ := send.Call(1, uintptr(unsafe.Pointer(p)), unsafe.Sizeof(*p))
	return count == 1
}
func mouse(flags, data uint32) bool {
	return inject(&packet{fields: [4]uint32{0, 0, data, flags}})
}
func key(code uint16, down bool) bool {
	var flags uint32
	if !down {
		flags = 2
	}
	if code >= 0x21 && code <= 0x2e {
		flags |= 1
	}
	return inject(&packet{kind: 1, fields: [4]uint32{uint32(code), flags}})
}

var special = map[string]uint16{
	"Backspace": 8, "Tab": 9, "Enter": 13, "ShiftLeft": 16, "ShiftRight": 16,
	"ControlLeft": 17, "ControlRight": 17, "Escape": 27, "Space": 32, "PageUp": 33,
	"PageDown": 34, "End": 35, "Home": 36, "ArrowLeft": 37, "ArrowUp": 38,
	"ArrowRight": 39, "ArrowDown": 40, "Delete": 46, "Comma": 188, "Period": 190,
	"Minus": 189, "Slash": 191,
}

func lookup(code string) uint16 {
	if len(code) == 4 && code[:3] == "Key" && code[3] >= 'A' && code[3] <= 'Z' {
		return uint16(code[3])
	}
	if len(code) == 6 && code[:5] == "Digit" && code[5] >= '0' && code[5] <= '9' {
		return uint16(code[5])
	}
	return special[code]
}
func (k *keyboard) apply(e Event) bool {
	switch e.Kind {
	case "key":
		code := lookup(e.Code)
		if code == 0 || (!e.Down && !k.keys[code]) {
			return true
		}
		if !key(code, e.Down) {
			return false
		}
		k.keys[code] = e.Down
		return true
	case "button":
		flag := uint32(2)
		if e.Code == "right" {
			flag = 8
		} else if e.Code != "left" {
			return false
		}
		if !e.Down && !k.buttons[flag] {
			return true
		}
		action := flag
		if !e.Down {
			action *= 2
		}
		if !mouse(action, 0) {
			return false
		}
		k.buttons[flag] = e.Down
		return true
	case "move":
		if e.X < 0 || e.X > 65535 || e.Y < 0 || e.Y > 65535 {
			return false
		}
		return inject(&packet{fields: [4]uint32{uint32(e.X), uint32(e.Y), 0, 0x8001}})
	case "wheel":
		if e.Y != 120 && e.Y != -120 {
			return false
		}
		return mouse(0x800, uint32(e.Y))
	}
	return false
}
func (k *keyboard) release() {
	for code, down := range k.keys {
		if down {
			key(code, false)
		}
	}
	for flag, down := range k.buttons {
		if down {
			mouse(flag*2, 0)
		}
	}
	clear(k.keys)
	clear(k.buttons)
}
