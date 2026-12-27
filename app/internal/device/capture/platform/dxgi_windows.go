//go:build windows && amd64 && cgo

package platform

/*
#cgo LDFLAGS: -ld3d11 -ldxgi -ldxguid
typedef struct Desktop Desktop;
Desktop *openScreen(unsigned id, int x, int y, int w, int h, int width, int height);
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
	pixels  *image.RGBA
	ready   bool
}

func (d *Desktop) Close() {
	if d.handle != nil {
		C.closeScreen(d.handle)
	}
	*d = Desktop{}
}

// BGRA のバッファは次の取得まで有効。静止中のタイムアウトでは直前の内容を維持する。
func (d *Desktop) BGRA(display capture.Display, size image.Point) *image.RGBA {
	b := display.Bounds
	if b.Empty() || size.X < 1 || size.Y < 1 || size.X > b.Dx() || size.Y > b.Dy() || b.Dx() > 8192 || b.Dy() > 8192 {
		return nil
	}
	if d.display != display || d.pixels == nil || d.pixels.Rect.Size() != size {
		d.Close()
	}
	for range 2 {
		if d.handle == nil {
			d.handle = C.openScreen(C.uint(display.ID), C.int(b.Min.X), C.int(b.Min.Y), C.int(b.Dx()), C.int(b.Dy()), C.int(size.X), C.int(size.Y))
			if d.handle == nil {
				return nil
			}
			d.pixels = new(reader).destination(capture.Display{ID: display.ID, Bounds: image.Rectangle{Max: size}})
			d.display = display
		}
		var wait C.uint
		if !d.ready {
			wait = 100
		}
		result := C.readScreen(d.handle, unsafe.Pointer(&d.pixels.Pix[0]), wait)
		if result > 0 || result == 0 && d.ready {
			d.ready = true
			return d.pixels
		}
		// スリープ復帰などで複製が失効した場合、同じモニターから取り直す。
		d.Close()
	}
	return nil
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
