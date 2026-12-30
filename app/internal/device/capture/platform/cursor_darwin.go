//go:build darwin && !ios && cgo

package platform

/*
#cgo LDFLAGS: -framework CoreGraphics -framework AppKit
#include <CoreGraphics/CoreGraphics.h>
int readCursorIcon(void *out, size_t length);
static int cursorLocation(CGPoint *point) {
 CGEventRef event = CGEventCreate(NULL);
 if (!event) return 0;
 *point = CGEventGetLocation(event);
 CFRelease(event);
 return 1;
}
*/
import "C"

import (
	"encoding/base64"
	"image"
	"time"
	"unsafe"
)

const SupportsCursor = true

type Pointer struct {
	next time.Time
	icon string
}

func (p *Pointer) Icon() string {
	now := time.Now()
	if now.Before(p.next) {
		return p.icon
	}

	const interval = 50 * time.Millisecond
	const size = 2 + 32*32*4
	p.next = now.Add(interval)
	var data [size]byte

	switch C.readCursorIcon(unsafe.Pointer(&data[0]), size) {
	case 0:
		p.icon = ""
	case 1:
		p.icon = base64.StdEncoding.EncodeToString(data[:])
	}

	return p.icon
}

func (*Pointer) Read() (image.Point, bool) {
	var point C.CGPoint
	if C.cursorLocation(&point) == 0 {
		return image.Point{}, false
	}

	return image.Pt(int(point.x), int(point.y)), true
}
