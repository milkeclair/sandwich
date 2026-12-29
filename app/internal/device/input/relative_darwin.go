//go:build darwin && !ios && cgo

package input

/*
#include <ApplicationServices/ApplicationServices.h>
*/
import "C"

import "image"

func nextPoint(bounds image.Rectangle, next image.Point) image.Point {
	return image.Pt(max(bounds.Min.X, min(bounds.Max.X-1, next.X)), max(bounds.Min.Y, min(bounds.Max.Y-1, next.Y)))
}

func (k *keyboard) relative(msg Event) bool {
	if msg.Kind == buttonEvent && !msg.Down {
		return k.button(msg)
	}

	state := C.CGEventCreate(0)
	if state == 0 {
		return false
	}
	defer C.CFRelease(C.CFTypeRef(state))

	point := C.CGEventGetLocation(state)
	display := C.CGDisplayBounds(C.CGDirectDisplayID(msg.Monitor))
	if !bool(C.CGRectContainsPoint(display, point)) {
		return true
	}

	k.point = point
	if msg.Kind != moveEvent {
		msg.Relative = false
		return k.apply(msg)
	}

	origin := image.Pt(int(display.origin.x), int(display.origin.y))
	size := image.Pt(int(display.size.width), int(display.size.height))
	next := nextPoint(image.Rectangle{Min: origin, Max: origin.Add(size)}, image.Pt(int(point.x), int(point.y)).Add(image.Pt(msg.X, msg.Y)))

	return k.post(k.deltaEvent(next, msg))
}

func (k *keyboard) deltaEvent(next image.Point, msg Event) C.CGEventRef {
	event := k.move(next.X, next.Y)
	if event != 0 {
		// 表示位置は共有画面内に収めても、視点操作には画面端を越えた分も渡す。
		C.CGEventSetIntegerValueField(event, C.kCGMouseEventDeltaX, C.int64_t(msg.X))
		C.CGEventSetIntegerValueField(event, C.kCGMouseEventDeltaY, C.int64_t(msg.Y))
	}
	return event
}
