//go:build windows && amd64

package input

import (
	"math"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

var (
	user              = windows.NewLazySystemDLL("user32.dll")
	send              = user.NewProc("SendInput")
	foregroundWindow  = user.NewProc("GetForegroundWindow")
	monitorFromWindow = user.NewProc("MonitorFromWindow")
	cursor            = user.NewProc("SetPhysicalCursorPos")
	keyState          = user.NewProc("GetAsyncKeyState")
)

type keyboard struct {
	keys    map[uint16]bool
	buttons map[uint32]bool
}

func newDevice() device {
	return &keyboard{keys: make(map[uint16]bool), buttons: make(map[uint32]bool)}
}

func (*keyboard) safe() bool {
	stop, _, _ := keyState.Call(windows.VK_F12)
	if stop&0x8000 != 0 {
		return false
	}

	return CanApprove()
}

// CanApprove は通常のデスクトップで承認画面を操作できるか確認する。
func CanApprove() bool {
	return winconsole.OnDefaultDesktop()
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

func mouse(flags, delta uint32) bool {
	return inject(&packet{fields: [4]uint32{0, 0, delta, flags}})
}

func key(code uint16, down bool) bool {
	stroke := keyPacket(code, down)

	return inject(&stroke)
}

func keyPacket(code uint16, down bool) packet {
	var flags uint32
	if !down {
		flags = 2
	}

	if code >= 0x21 && code <= 0x2e {
		flags |= 1
	}

	if scan, ok := modifierScans[code]; ok {
		const scanCode = 8
		const extended = 1

		flags |= scanCode
		if scan.extended {
			flags |= extended
		}

		return packet{kind: 1, fields: [4]uint32{scan.value << 16, flags}}
	}

	return packet{kind: 1, fields: [4]uint32{uint32(code), flags}}
}

// 右Shiftは固有のスキャンコード、右Ctrlと右Altは拡張フラグで左右を区別する。
var modifierScans = map[uint16]struct {
	value    uint32
	extended bool
}{
	windows.VK_LSHIFT: {0x2a, false}, windows.VK_RSHIFT: {0x36, false},
	windows.VK_LCONTROL: {0x1d, false}, windows.VK_RCONTROL: {0x1d, true},
	windows.VK_LMENU: {0x38, false}, windows.VK_RMENU: {0x38, true},
	windows.VK_LWIN: {0x5b, true}, windows.VK_RWIN: {0x5c, true},
}

var special = map[string]uint16{
	"IMEOn":        windows.VK_IME_ON,
	"IMEOff":       windows.VK_IME_OFF,
	"Backspace":    windows.VK_BACK,
	"Tab":          windows.VK_TAB,
	"Enter":        windows.VK_RETURN,
	"ShiftLeft":    windows.VK_LSHIFT,
	"ShiftRight":   windows.VK_RSHIFT,
	"ControlLeft":  windows.VK_LCONTROL,
	"ControlRight": windows.VK_RCONTROL,
	"AltLeft":      windows.VK_LMENU,
	"AltRight":     windows.VK_RMENU,
	"MetaLeft":     windows.VK_LWIN,
	"MetaRight":    windows.VK_RWIN,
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
	released          = false
	leftDown   uint32 = 2
	rightDown  uint32 = 8
	upFactor          = 2
	mouseWheel        = 0x800
)

func typeSymbol(value rune) bool {
	if value < 0 || value > math.MaxUint16 {
		return false
	}

	pair := unicodePair(uint16(value))
	count, _, _ := send.Call(uintptr(len(pair)), uintptr(unsafe.Pointer(&pair[0])), unsafe.Sizeof(pair[0]))

	return count == uintptr(len(pair))
}

func unicodePair(value uint16) [2]packet {
	const unicodeKey = 4
	const keyUp = 2
	const scanOffset = 16
	scan := uint32(value) << scanOffset

	return [2]packet{
		{kind: 1, fields: [4]uint32{scan, unicodeKey}},
		{kind: 1, fields: [4]uint32{scan, unicodeKey | keyUp}},
	}
}
