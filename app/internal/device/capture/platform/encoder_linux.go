//go:build linux && !android && cgo

package platform

/*
#cgo CXXFLAGS: -fno-exceptions
#cgo LDFLAGS: -ldl
void *openEncoder(int,int,int,int);
void closeEncoder(void *);
int compressFrame(void *,const unsigned char *,int,int,int,void **);
void unlockFrame(void *);
*/
import "C"

import (
	"image"
	"unsafe"
)

type Profile struct {
	Size image.Point
	FPS  int
}

type Encoder struct {
	profile Profile
	handle  unsafe.Pointer
}

// Open は画面の寸法かFPSが変わったときだけドライバーを初期化し直す。
func (e *Encoder) Open(profile Profile, bps int) bool {
	if e.handle != nil && e.profile == profile {
		return true
	}
	e.Close()
	size := profile.Size
	if size.X < 2 || size.Y < 2 || size.X > 8192 || size.Y > 8192 || size.X%2 != 0 || size.Y%2 != 0 || profile.FPS <= 0 || bps <= 0 {
		return false
	}
	e.handle = C.openEncoder(C.int(size.X), C.int(size.Y), C.int(profile.FPS), C.int(bps))
	e.profile = profile
	return e.handle != nil
}

func (e *Encoder) Close() {
	if e.handle != nil {
		C.closeEncoder(e.handle)
		e.handle = nil
	}
}

type Quality struct {
	BPS int
	Key bool
}

func (e *Encoder) Encode(frame *image.RGBA, quality Quality) []byte {
	size := e.profile.Size
	if e.handle == nil || frame == nil || frame.Rect.Dx() < size.X || frame.Rect.Dy() < size.Y || frame.Stride < size.X*4 || frame.Stride > 1<<26 || int64(len(frame.Pix)) < int64(size.Y-1)*int64(frame.Stride)+int64(size.X)*4 {
		return nil
	}
	var payload unsafe.Pointer
	var key C.int
	if quality.Key {
		key = 1
	}
	n := C.compressFrame(e.handle, (*C.uchar)(&frame.Pix[0]), C.int(frame.Stride), C.int(quality.BPS), key, &payload)
	if n <= 0 {
		return nil
	}
	defer C.unlockFrame(e.handle)
	return C.GoBytes(payload, n)
}
