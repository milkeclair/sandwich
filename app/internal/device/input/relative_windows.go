//go:build windows && amd64

package input

import (
	"math"
	"unsafe"
)

var monitorAtPoint = user.NewProc("MonitorFromPoint")

func relativePacket(x, y int) packet {
	const move = 0x0001
	// MOUSEINPUT の dx, dy は符号付き LONG。絶対座標フラグを付けない。
	return packet{fields: [4]uint32{uint32(x & math.MaxUint32), uint32(y & math.MaxUint32), 0, move}}
}

func (k *keyboard) acceptRelative(event Event) bool {
	if event.Kind == buttonEvent && !event.Down {
		return true
	}

	if event.Monitor == 0 || event.Monitor != k.foreground() {
		return false
	}

	if event.Kind == moveEvent {
		return true
	}

	// 相対移動で別画面に出ても、見えていない位置をクリックしない。
	var point uint64

	ok, _, _ := physicalCursor.Call(uintptr(unsafe.Pointer(&point)))
	if ok == 0 {
		return false
	}

	monitor, _, _ := monitorAtPoint.Call(uintptr(point), 0)

	return monitorID(monitor) == event.Monitor
}

func moveMouse(event Event) bool {
	if event.Relative {
		movement := relativePacket(event.X, event.Y)

		return inject(&movement)
	}

	ok, _, _ := cursor.Call(uintptr(event.X), uintptr(event.Y))

	return ok != 0
}
