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
	stop, _, _ := state.Call(windows.VK_F12)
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
	defer func() { _, _, _ = closeDesktop.Call(handle) }()
	var name [128]uint16
	var size uint32
	const objectName = 2
	ok, _, _ := desktopInfo.Call(handle, objectName, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&size)))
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
	"Backspace":    windows.VK_BACK,
	"Tab":          windows.VK_TAB,
	"Enter":        windows.VK_RETURN,
	"ShiftLeft":    windows.VK_SHIFT,
	"ShiftRight":   windows.VK_SHIFT,
	"ControlLeft":  windows.VK_CONTROL,
	"ControlRight": windows.VK_CONTROL,
	"Escape":       windows.VK_ESCAPE,
	"Space":        windows.VK_SPACE,
	"PageUp":       windows.VK_PRIOR,
	"PageDown":     windows.VK_NEXT,
	"End":          windows.VK_END,
	"Home":         windows.VK_HOME,
	"ArrowLeft":    windows.VK_LEFT,
	"ArrowUp":      windows.VK_UP,
	"ArrowRight":   windows.VK_RIGHT,
	"ArrowDown":    windows.VK_DOWN,
	"Delete":       windows.VK_DELETE,
	"Comma":        windows.VK_OEM_COMMA,
	"Period":       windows.VK_OEM_PERIOD,
	"Minus":        windows.VK_OEM_MINUS,
	"Slash":        windows.VK_OEM_2,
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

const (
	leftDown   uint32 = 2
	rightDown  uint32 = 8
	upFactor          = 2
	mouseWheel        = 0x800
)

func (k *keyboard) apply(event Event) bool {
	switch event.Kind {
	case "focus":
		_, _, _ = enumWindows.Call(focusWindow, uintptr(event.Monitor))
		return true
	case keyEvent:
		code := lookup(event.Code)
		if code == 0 || (!event.Down && !k.keys[code]) {
			return true
		}
		if !key(code, event.Down) {
			return false
		}
		k.keys[code] = event.Down
		return true
	case buttonEvent:
		flag := leftDown
		if event.Code == "right" {
			flag = rightDown
		} else if event.Code != "left" {
			return false
		}
		if !event.Down && !k.buttons[flag] {
			return true
		}
		action := flag
		if !event.Down {
			action *= upFactor
		}
		if !mouse(action, 0) {
			return false
		}
		k.buttons[flag] = event.Down
		return true
	case "move":
		ok, _, _ := cursor.Call(uintptr(event.X), uintptr(event.Y))
		return ok != 0
	case "wheel":
		if event.Y != 120 && event.Y != -120 {
			return false
		}
		return mouse(mouseWheel, uint32(event.Y))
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
			mouse(flag*upFactor, 0)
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
