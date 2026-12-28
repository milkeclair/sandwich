//go:build windows && amd64

package input

import (
	"image"
	"math"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func (*keyboard) administrativeTarget(event Event) *managerTarget {
	target, err := currentAdministrativeWindow()
	if err != nil {
		return nil
	}

	defer func() { _ = windows.CloseHandle(target.process) }()

	switch event.Kind {
	case moveEvent, buttonEvent:
		if event.X < math.MinInt32 || event.X > math.MaxInt32 || event.Y < math.MinInt32 || event.Y > math.MaxInt32 ||
			!target.contains(int32(event.X), int32(event.Y)) {
			return nil
		}
	case wheelEvent:
		if !target.cursorScoped() {
			return nil
		}
	case keyEvent:
	default:
		return nil
	}

	return &managerTarget{Window: uint64(target.hwnd), PID: target.pid}
}

func (target administrativeWindow) apply(action managerAction) bool {
	if !target.active() {
		return false
	}

	if !managerModifiersReleased() {
		return false
	}

	switch action.Kind {
	case keyEvent:
		return target.stroke(action.Code)
	case textAction:
		return target.typeText(action.Text)
	case moveEvent:
		return target.pointer(action.Point, "")
	case clickAction:
		return target.pointer(action.Point, action.Code)
	case wheelEvent:
		return target.cursorScoped() && mouse(mouseWheel, uint32(action.Scroll&math.MaxUint32))
	}

	return false
}

func managerModifiersReleased() bool {
	for _, code := range []uintptr{windows.VK_SHIFT, windows.VK_CONTROL, windows.VK_MENU, windows.VK_LWIN, windows.VK_RWIN} {
		flags, _, _ := keyState.Call(code)
		if flags&0x8000 != 0 {
			return false
		}
	}

	return true
}

func (target administrativeWindow) contains(x, y int32) bool {
	return winconsole.PointInWindow(winconsole.WindowTarget{Window: windows.HWND(target.hwnd), PID: target.pid}, image.Pt(int(x), int(y)))
}

func (target administrativeWindow) pointer(point *managerPoint, button string) bool {
	x, y := *point.X, *point.Y
	if !target.contains(x, y) {
		return false
	}

	if moved, _, _ := cursor.Call(uintptr(winconsole.CoordinateBits(x)), uintptr(winconsole.CoordinateBits(y))); moved == 0 {
		return false
	}

	if button == "" {
		return true
	}

	if !target.cursorScoped() {
		return false
	}

	flag := leftDown
	if button == rightButton {
		flag = rightDown
	}

	return target.pair(
		packet{fields: [4]uint32{0, 0, 0, flag}},
		packet{fields: [4]uint32{0, 0, 0, flag * upFactor}},
	)
}

func (target administrativeWindow) cursorScoped() bool {
	var point struct{ X, Y int32 }
	ok, _, _ := physicalCursor.Call(uintptr(unsafe.Pointer(&point)))

	return ok != 0 && target.contains(point.X, point.Y) && target.active()
}

func (target administrativeWindow) stroke(name string) bool {
	return sendKeyStroke(lookup(name), target.active)
}

func (target administrativeWindow) pair(down, up packet) bool {
	return sendInputBatch([]packet{down, up}, target.active)
}

func (target administrativeWindow) typeText(text string) bool {
	for _, character := range text {
		if !sendUnicodeStroke(character, target.active) {
			return false
		}
	}

	return true
}
