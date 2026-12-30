//go:build windows && amd64

package input

import (
	"image"
	"math"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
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
	point, ok := currentPointer()

	return ok && point.monitor() == event.Monitor
}

type physicalPoint struct{ X, Y int32 }

func currentPointer() (physicalPoint, bool) {
	var point physicalPoint
	ok, _, _ := physicalCursor.Call(uintptr(unsafe.Pointer(&point)))

	return point, ok != 0
}

func (point physicalPoint) monitor() uint32 {
	packed := winconsole.PackPoint(point.X, point.Y)
	monitor, _, _ := monitorAtPoint.Call(uintptr(packed), 0)

	return monitorID(monitor)
}

func absoluteClickReady(event Event) bool {
	point, ok := currentPointer()

	return ok && point.matches(event, point.monitor())
}

func (point physicalPoint) matches(event Event, monitor uint32) bool {
	return monitor != 0 && monitor == event.Monitor && int(point.X) == event.X && int(point.Y) == event.Y
}

func moveMouse(point image.Point, relative bool) bool {
	if relative {
		movement := relativePacket(point.X, point.Y)

		return inject(&movement)
	}

	ok, _, _ := cursor.Call(uintptr(point.X), uintptr(point.Y))

	return ok != 0
}
