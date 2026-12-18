//go:build darwin && !ios && cgo

package platform

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -fblocks
#cgo LDFLAGS: -framework Foundation -framework ScreenCaptureKit -framework CoreGraphics
#include <CoreGraphics/CoreGraphics.h>
int snapshot(CGRect bounds, void *pixels, size_t width, size_t height);
*/
import "C"

import (
	"image"
	"sort"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

// Screens は入力位置の計算にも使うモニター順を返します。
func Screens() capture.Layout {
	var ids [64]C.CGDirectDisplayID
	var count C.uint32_t
	if C.CGGetActiveDisplayList(C.uint32_t(len(ids)), &ids[0], &count) != 0 {
		return nil
	}
	var screens capture.Layout
	for _, display := range ids[:count] {
		if C.CGDisplayIsInMirrorSet(display) != 0 && C.CGDisplayMirrorsDisplay(display) != 0 {
			continue
		}
		b := C.CGDisplayBounds(display)
		x, y := int(b.origin.x), int(b.origin.y)
		screens = append(screens, capture.Display{ID: uint32(display), Bounds: image.Rect(x, y, x+int(b.size.width), y+int(b.size.height))})
	}
	main := uint32(C.CGMainDisplayID())
	sort.Slice(screens, func(i, j int) bool {
		first, second := screens[i], screens[j]
		if first.ID == main || second.ID == main {
			return first.ID == main && second.ID != main
		}
		if first.Bounds.Min.X == second.Bounds.Min.X {
			return first.Bounds.Min.Y < second.Bounds.Min.Y
		}
		return first.Bounds.Min.X < second.Bounds.Min.X
	})
	return screens
}

// Frame はモニターの位置が変わると画像の取得を拒否します。
func Frame(display capture.Display) *image.RGBA {
	bounds := display.Bounds
	if bounds.Empty() || bounds.Dx() > 8192 || bounds.Dy() > 8192 {
		return nil
	}
	frame := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	rect := C.CGDisplayBounds(C.CGDirectDisplayID(display.ID))
	if int(rect.origin.x) != bounds.Min.X || int(rect.origin.y) != bounds.Min.Y || int(rect.size.width) != bounds.Dx() || int(rect.size.height) != bounds.Dy() {
		return nil
	}
	if C.snapshot(rect, unsafe.Pointer(&frame.Pix[0]), C.size_t(bounds.Dx()), C.size_t(bounds.Dy())) == 0 {
		return nil
	}
	return frame
}
