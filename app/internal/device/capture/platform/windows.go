//go:build windows && amd64

package platform

import (
	"image"
	"math"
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
	callback     = windows.NewCallback(func(id uintptr, _ uintptr, bounds *[4]int32, _ uintptr) uintptr {
		// 前面ウィンドウの判定と同じ下位32ビットを表示IDに使う。
		monitor := uint32(id & math.MaxUint32)
		found = append(found, capture.Display{ID: monitor, Bounds: image.Rect(int(bounds[0]), int(bounds[1]), int(bounds[2]), int(bounds[3]))})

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
		first, second := found[i].Bounds.Min, found[j].Bounds.Min
		if first == (image.Point{}) || second == (image.Point{}) {
			return first != second && first == (image.Point{})
		}

		if first.X == second.X {
			return first.Y < second.Y
		}

		return first.X < second.X
	})

	return found
}

const copyLayered = 0x40CC0020

func Frame(d capture.Display) *image.RGBA {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	bounds := d.Bounds
	width, height := uintptr(bounds.Dx()), uintptr(bounds.Dy())

	src, _, _ := acquire.Call(0)
	if src == 0 {
		return nil
	}

	defer func() { _, _, _ = release.Call(0, src) }()

	dst, _, _ := create.Call(src)
	if dst == 0 {
		return nil
	}

	defer func() { _, _, _ = destroy.Call(dst) }()

	bmp, _, _ := bitmap.Call(src, width, height)
	if bmp == 0 {
		return nil
	}

	defer func() { _, _, _ = remove.Call(bmp) }()

	return surface{dst: dst, bmp: bmp}.copy(src, bounds)
}

type surface struct{ dst, bmp uintptr }

func (target surface) copy(src uintptr, bounds image.Rectangle) *image.RGBA {
	dst, bmp := target.dst, target.bmp
	width, height := uintptr(bounds.Dx()), uintptr(bounds.Dy())

	old, _, _ := selectObject.Call(dst, bmp)
	if old == 0 {
		return nil
	}

	ok, _, _ := blit.Call(dst, 0, 0, width, height, src, uintptr(bounds.Min.X), uintptr(bounds.Min.Y), copyLayered)
	_, _, _ = selectObject.Call(dst, old)

	if ok == 0 {
		return nil
	}

	if width == 0 || height == 0 || width > math.MaxInt32 || height > math.MaxInt32 {
		return nil
	}

	frame := image.NewRGBA(image.Rect(0, 0, int(width), int(height)))
	info := [11]uint32{40, uint32(width), 0 - uint32(height), 1 | 32<<16}

	n, _, _ := pixels.Call(dst, bmp, 0, height, uintptr(unsafe.Pointer(&frame.Pix[0])), uintptr(unsafe.Pointer(&info)), 0)
	if n != height {
		return nil
	}

	p := frame.Pix
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+2], p[i+3] = p[i+2], p[i], 255
	}

	return frame
}
