//go:build darwin && !ios && cgo

package platform

/*
#cgo LDFLAGS: -framework CoreGraphics
#include <CoreGraphics/CoreGraphics.h>
static int cursorLocation(CGPoint *point) {
 CGEventRef event = CGEventCreate(NULL);
 if (!event) return 0;
 *point = CGEventGetLocation(event);
 CFRelease(event);
 return 1;
}
*/
import "C"

import "image"

const SupportsCursor = true

type Pointer struct{}

func (*Pointer) Icon() string { return "" }

func (*Pointer) Read() (image.Point, bool) {
	var point C.CGPoint
	if C.cursorLocation(&point) == 0 {
		return image.Point{}, false
	}

	return image.Pt(int(point.x), int(point.y)), true
}
