//go:build linux && cgo && !android

package platform

/*
#cgo pkg-config: x11 xrandr
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/extensions/Xrandr.h>
#include <stdint.h>

static int captureRect(Display *d,int x,int y,int w,int h,uint8_t *dst) {
    XImage *img=XGetImage(d,DefaultRootWindow(d),x,y,w,h,AllPlanes,ZPixmap);
    if(!img) return 0;
    int ok=img->red_mask==0xff0000 && img->green_mask==0xff00 && img->blue_mask==0xff;
    if(ok) {
        for(int j=0;j<h;j++) for(int i=0;i<w;i++) {
            unsigned long pixel=XGetPixel(img,i,j);
            *dst++=pixel>>16; *dst++=pixel>>8; *dst++=pixel; *dst++=255;
        }
    }
    XDestroyImage(img);
    return ok;
}
*/
import "C"

import (
	"image"
	"os"
	"sort"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func Screens() capture.Layout {
	if os.Getenv("XDG_SESSION_TYPE") != "x11" || os.Getenv("WAYLAND_DISPLAY") != "" {
		return nil
	}
	d := C.XOpenDisplay(nil)
	if d == nil {
		return nil
	}
	defer C.XCloseDisplay(d)
	var count, major, minor C.int
	if C.XRRQueryVersion(d, &major, &minor) == 0 || major < 1 || major == 1 && minor < 5 {
		return nil
	}
	monitors := C.XRRGetMonitors(d, C.XDefaultRootWindow(d), 1, &count)
	if monitors == nil {
		return nil
	}
	defer C.XRRFreeMonitors(monitors)
	if count < 1 || count > 64 {
		return nil
	}
	var result capture.Layout
	var primary uint32
	for _, m := range unsafe.Slice(monitors, int(count)) {
		x, y := int(m.x), int(m.y)
		id := uint32(m.name)
		if m.primary != 0 {
			primary = id
		}
		result = append(result, capture.Display{ID: id, Bounds: image.Rect(x, y, x+int(m.width), y+int(m.height))})
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.ID == primary || b.ID == primary {
			return a.ID == primary && b.ID != primary
		}
		if a.Bounds.Min.X != b.Bounds.Min.X {
			return a.Bounds.Min.X < b.Bounds.Min.X
		}
		return a.Bounds.Min.Y < b.Bounds.Min.Y
	})
	return result
}

func Frame(screen capture.Display) *image.RGBA {
	b := screen.Bounds
	if b.Empty() || b.Dx() > 8192 || b.Dy() > 8192 {
		return nil
	}
	d := C.XOpenDisplay(nil)
	if d == nil {
		return nil
	}
	defer C.XCloseDisplay(d)
	n := C.XDefaultScreen(d)
	if !b.In(image.Rect(0, 0, int(C.XDisplayWidth(d, n)), int(C.XDisplayHeight(d, n)))) {
		return nil
	}
	f := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	if C.captureRect(d, C.int(b.Min.X), C.int(b.Min.Y), C.int(b.Dx()), C.int(b.Dy()), (*C.uint8_t)(&f.Pix[0])) == 0 {
		return nil
	}
	return f
}
