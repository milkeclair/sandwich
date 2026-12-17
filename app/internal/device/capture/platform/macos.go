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

func Screens() capture.Layout {
	var ids [64]C.CGDirectDisplayID
	var count C.uint32_t
	if C.CGGetActiveDisplayList(64, &ids[0], &count) != 0 {
		return nil
	}
	var screens capture.Layout
	for _, id := range ids[:count] {
		if C.CGDisplayIsInMirrorSet(id) != 0 && C.CGDisplayMirrorsDisplay(id) != 0 {
			continue
		}
		b := C.CGDisplayBounds(id)
		x, y := int(b.origin.x), int(b.origin.y)
		screens = append(screens, capture.Display{ID: uint32(id), Bounds: image.Rect(x, y, x+int(b.size.width), y+int(b.size.height))})
	}
	main := uint32(C.CGMainDisplayID())
	sort.Slice(screens, func(i, j int) bool {
		a, b := screens[i], screens[j]
		if a.ID == main || b.ID == main {
			return a.ID == main && b.ID != main
		}
		if a.Bounds.Min.X == b.Bounds.Min.X {
			return a.Bounds.Min.Y < b.Bounds.Min.Y
		}
		return a.Bounds.Min.X < b.Bounds.Min.X
	})
	return screens
}

func Frame(d capture.Display) *image.RGBA {
	b := d.Bounds
	if b.Empty() || b.Dx() > 8192 || b.Dy() > 8192 {
		return nil
	}
	frame := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	rect := C.CGDisplayBounds(C.CGDirectDisplayID(d.ID))
	if int(rect.origin.x) != b.Min.X || int(rect.origin.y) != b.Min.Y || int(rect.size.width) != b.Dx() || int(rect.size.height) != b.Dy() {
		return nil
	}
	if C.snapshot(rect, unsafe.Pointer(&frame.Pix[0]), C.size_t(b.Dx()), C.size_t(b.Dy())) == 0 {
		return nil
	}
	return frame
}
