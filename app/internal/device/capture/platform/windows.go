//go:build windows && amd64

package platform

import (
	"image"
	"runtime"
	"sort"
	"sync"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"golang.org/x/sys/windows"
)

var (
	user         = windows.NewLazySystemDLL("user32.dll")
	gdi          = windows.NewLazySystemDLL("gdi32.dll")
	enumerate    = user.NewProc("EnumDisplayMonitors")
	acquire      = user.NewProc("GetDC")
	release      = user.NewProc("ReleaseDC")
	create       = gdi.NewProc("CreateCompatibleDC")
	destroy      = gdi.NewProc("DeleteDC")
	bitmap       = gdi.NewProc("CreateCompatibleBitmap")
	remove       = gdi.NewProc("DeleteObject")
	selectObject = gdi.NewProc("SelectObject")
	blit         = gdi.NewProc("BitBlt")
	pixels       = gdi.NewProc("GetDIBits")
	lock         sync.Mutex
	found        capture.Layout
	callback     = windows.NewCallback(func(id, dc uintptr, r *[4]int32, data uintptr) uintptr {
		found = append(found, capture.Display{ID: uint32(id), Bounds: image.Rect(int(r[0]), int(r[1]), int(r[2]), int(r[3]))})
		return 1
	})
)

func Screens() capture.Layout {
	lock.Lock()
	defer lock.Unlock()
	found = nil
	ok, _, _ := enumerate.Call(0, 0, callback, 0)
	if ok == 0 {
		return nil
	}
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i].Bounds.Min, found[j].Bounds.Min
		if a == (image.Point{}) || b == (image.Point{}) {
			return a != b && a == (image.Point{})
		}
		if a.X == b.X {
			return a.Y < b.Y
		}
		return a.X < b.X
	})
	return found
}

func Frame(d capture.Display) *image.RGBA {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r := d.Bounds
	w, h := uintptr(r.Dx()), uintptr(r.Dy())
	src, _, _ := acquire.Call(0)
	if src == 0 {
		return nil
	}
	defer release.Call(0, src)
	dst, _, _ := create.Call(src)
	if dst == 0 {
		return nil
	}
	defer destroy.Call(dst)
	bmp, _, _ := bitmap.Call(src, w, h)
	if bmp == 0 {
		return nil
	}
	defer remove.Call(bmp)
	old, _, _ := selectObject.Call(dst, bmp)
	if old == 0 {
		return nil
	}
	ok, _, _ := blit.Call(dst, 0, 0, w, h, src, uintptr(r.Min.X), uintptr(r.Min.Y), 0x40CC0020)
	selectObject.Call(dst, old)
	if ok == 0 {
		return nil
	}
	frame := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	info := [11]uint32{40, uint32(w), uint32(-int32(h)), 1 | 32<<16}
	n, _, _ := pixels.Call(dst, bmp, 0, h, uintptr(unsafe.Pointer(&frame.Pix[0])), uintptr(unsafe.Pointer(&info)), 0)
	if n != h {
		return nil
	}
	p := frame.Pix
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+2], p[i+3] = p[i+2], p[i], 255
	}
	return frame
}
