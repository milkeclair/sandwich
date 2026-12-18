//go:build windows && cgo

package h264

/*
#cgo LDFLAGS: -lmfplat -lole32
#include <stdint.h>
typedef struct State State;
State *openVideo(int w,int h,int fps);
void closeVideo(State *s);
int submitFrame(State *s,uint8_t *pixels,int stride,uint8_t *data,int capacity);
*/
import "C"

import (
	"image"
	"runtime"
	"unsafe"
)

type Encoder struct {
	fps   int
	state *C.State
	size  image.Point
}

func (e *Encoder) RequestKeyframe() { e.Close() }

func (e *Encoder) Close() {
	if e.state != nil {
		C.closeVideo(e.state)
		e.state = nil
		runtime.UnlockOSThread()
	}
}

func (e *Encoder) Encode(frame *image.RGBA, fps int) []byte {
	if frame == nil || (fps != 30 && fps != 60) {
		return nil
	}
	w, h := frame.Rect.Dx()&^1, frame.Rect.Dy()&^1
	if w < 2 || h < 2 || w > 8192 || h > 8192 || frame.Stride < 4*w || frame.Stride > 1<<26 || int64(frame.Stride)*int64(h-1)+int64(w*4) > int64(len(frame.Pix)) {
		return nil
	}
	if e.state == nil || fps != e.fps || e.size != image.Pt(w, h) {
		e.Close()
		// COM の初期化と終了は同一スレッドで行う。
		runtime.LockOSThread()
		e.state = C.openVideo(C.int(w), C.int(h), C.int(fps))
		if e.state == nil {
			runtime.UnlockOSThread()
			return nil
		}
		e.fps = fps
		e.size = image.Pt(w, h)
	}
	out := make([]byte, min(1<<24, w*h*2+65536))
	n := C.submitFrame(e.state, (*C.uint8_t)(unsafe.Pointer(&frame.Pix[0])), C.int(frame.Stride), (*C.uint8_t)(unsafe.Pointer(&out[0])), C.int(len(out)))
	if n < 0 {
		return nil
	}
	return out[:n]
}
