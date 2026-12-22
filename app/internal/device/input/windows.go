//go:build windows && amd64

package input

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user              = windows.NewLazySystemDLL("user32.dll")
	send              = user.NewProc("SendInput")
	foregroundWindow  = user.NewProc("GetForegroundWindow")
	monitorFromWindow = user.NewProc("MonitorFromWindow")
	cursor            = user.NewProc("SetPhysicalCursorPos")
	state             = user.NewProc("GetAsyncKeyState")
	desktop           = user.NewProc("OpenInputDesktop")
	closeDesktop      = user.NewProc("CloseDesktop")
	desktopInfo       = user.NewProc("GetUserObjectInformationW")
)

type keyboard struct {
	keys    map[uint16]bool
	buttons map[uint32]bool
}

func newDevice() device {
	return &keyboard{keys: make(map[uint16]bool), buttons: make(map[uint32]bool)}
}

func (*keyboard) safe() bool {
	stop, _, _ := state.Call(0x7b)
	if stop&0x8000 != 0 {
		return false
	}
	return CanApprove()
}

// CanApprove は通常のデスクトップで承認画面を操作できるか確認する。
func CanApprove() bool {
	handle, _, _ := desktop.Call(0, 0, 1)
	if handle == 0 {
		return false
	}
	defer closeDesktop.Call(handle)
	var name [128]uint16
	var size uint32
	ok, _, _ := desktopInfo.Call(handle, 2, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&size)))
	if ok == 0 || windows.UTF16ToString(name[:]) != "Default" {
		return false
	}
	// 切断されたセッションでも OpenInputDesktop は復帰先を返すことがある。
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil {
		return false
	}
	return sameConsole(session, windows.WTSGetActiveConsoleSessionId())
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
	case "focus":
		enumWindows.Call(focusWindow, uintptr(e.Monitor))
		return true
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
		ok, _, _ := cursor.Call(uintptr(e.X), uintptr(e.Y))
		return ok != 0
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

func (*keyboard) foreground() uint32 {
	window, _, _ := foregroundWindow.Call()
	if window == 0 {
		return 0
	}
	monitor, _, _ := monitorFromWindow.Call(window, 0)
	return uint32(monitor)
}
