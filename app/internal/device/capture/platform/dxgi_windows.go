//go:build windows && amd64 && cgo

package platform

/*
#cgo LDFLAGS: -ld3d11 -ldxgi -ldxguid
typedef struct Desktop Desktop;
Desktop *openScreen(unsigned id, int x, int y, int w, int h, int width, int height, unsigned fps);
int encodeScreen(Desktop *, unsigned, int, void **);
void releaseScreen(Desktop *);
int readScreen(Desktop *screen, void *pixels, unsigned timeout);
void closeScreen(Desktop *screen);
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

type Desktop struct {
	handle  *C.Desktop
	display capture.Display
	size    image.Point
	fps     int
	pixels  *image.RGBA
	ready   bool
}

func (d *Desktop) Close() {
	if d.handle != nil {
		C.closeScreen(d.handle)
	}
	*d = Desktop{}
}

func (d *Desktop) open(display capture.Display, size image.Point, fps int) bool {
	b := display.Bounds
	if b.Empty() || size.X < 1 || size.Y < 1 || size.X > b.Dx() || size.Y > b.Dy() || b.Dx() > 8192 || b.Dy() > 8192 {
		return false
	}
	if d.display != display || d.size != size || d.fps != fps {
		d.Close()
	}
	if d.handle != nil {
		return true
	}
	d.handle = C.openScreen(C.uint(display.ID), C.int(b.Min.X), C.int(b.Min.Y), C.int(b.Dx()), C.int(b.Dy()), C.int(size.X), C.int(size.Y), C.uint(fps))
	if d.handle == nil {
		return false
	}
	d.display, d.size, d.fps = display, size, fps
	if fps == 0 {
		d.pixels = new(reader).destination(capture.Display{ID: display.ID, Bounds: image.Rectangle{Max: size}})
	}
	return true
}

// 静止中は直前の画像を使う。複製が失効した場合は同じ画面を再取得する。
func (d *Desktop) read(display capture.Display, size image.Point, fps int) bool {
	for range 2 {
		if !d.open(display, size, fps) {
			return false
		}
		var wait C.uint
		if !d.ready {
			wait = 100
		}
		var pixels unsafe.Pointer
		if d.pixels != nil {
			pixels = unsafe.Pointer(&d.pixels.Pix[0])
		}
		result := C.readScreen(d.handle, pixels, wait)
		if result > 0 || result == 0 && d.ready {
			d.ready = true
			return true
		}
		d.Close()
	}
	return false
}

func (d *Desktop) BGRA(display capture.Display, size image.Point) *image.RGBA {
	if !d.read(display, size, 0) {
		return nil
	}
	return d.pixels
}

// SupportsAV1 は切替先を含めて同じ方式で全画面を送れる場合に限る。
func SupportsAV1(screens capture.Layout) bool {
	const probeFPS = 60

	for _, display := range screens {
		var d Desktop
		size := display.Bounds.Size()
		if size.X%2 != 0 || size.Y%2 != 0 || !d.open(display, size, probeFPS) {
			return false
		}
		d.Close()
	}
	return len(screens) > 0
}

func (d *Desktop) Acquire(display capture.Display, size image.Point, fps int) bool {
	return (fps == 30 || fps == 60) && d.read(display, size, fps)
}

func (d *Desktop) Encode(bps int, key bool) []byte {
	if !d.ready || d.fps == 0 {
		return nil
	}
	var force C.int
	if key {
		force = 1
	}
	var data unsafe.Pointer
	length := C.encodeScreen(d.handle, C.uint(bps), force, &data)
	if length <= 0 {
		return nil
	}
	defer C.releaseScreen(d.handle)
	return C.GoBytes(data, length)
}

func NewReader() func(capture.Display) *image.RGBA {
	return func(display capture.Display) *image.RGBA {
		var d Desktop
		defer d.Close()
		frame := d.BGRA(display, display.Bounds.Size())
		if frame != nil {
			p := frame.Pix
			for i := 0; i < len(p); i += 4 {
				p[i], p[i+2], p[i+3] = p[i+2], p[i], 255
			}
		}
		return frame
	}
}
