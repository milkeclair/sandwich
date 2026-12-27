//go:build darwin && !ios && cgo

package vp9

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework Metal
#include <stdlib.h>
#include <vpx/vpx_image.h>
void *metalCreate(const char *);
void metalRelease(void *);
int metalConvert(void *,const unsigned char *,unsigned,unsigned,vpx_image_t *);
*/
import "C"

import (
	_ "embed"
	"unsafe"
)

//go:embed scale.metal
var kernel string

type accelerator struct{ handle unsafe.Pointer }

func (a *accelerator) close() {
	if a.handle != nil {
		C.metalRelease(a.handle)
		a.handle = nil
	}
}

func (a *accelerator) convert(encoder *Encoder, options compression) bool {
	if a.handle == nil {
		raw := C.CString(kernel)
		defer C.free(unsafe.Pointer(raw))
		a.handle = C.metalCreate(raw)
	}
	if a.handle == nil {
		return false
	}
	src := options.frame
	return C.metalConvert(a.handle, (*C.uchar)(unsafe.Pointer(&src.Pix[0])), C.uint(src.Rect.Dx()), C.uint(src.Rect.Dy()), &encoder.codec.image) == 0
}
