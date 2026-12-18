//go:build linux && !android && cgo

package portal

/*
#cgo pkg-config: libpipewire-0.3
#cgo LDFLAGS: -Wl,-Bstatic -lyuv -Wl,-Bdynamic -lm
#include "stream.h"
*/
import "C"

import (
	"image"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/capture"

	"golang.org/x/sys/unix"
)

type stream struct {
	pipe  *C.Screen
	frame *image.RGBA
	ready bool
}

var initPipeWire = sync.OnceFunc(func() { C.pw_init(nil, nil) })

func openStream(fd int, m capture.Display) *stream {
	initPipeWire()
	owned, err := unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 3)
	if err != nil {
		return nil
	}
	pipe := C.start(C.int(owned), C.uint(m.ID))
	if pipe == nil {
		return nil
	}
	return &stream{pipe: pipe, frame: image.NewRGBA(m.Bounds)}
}
func (v *stream) close() { C.stop(v.pipe) }
func (s *Session) Frame(m capture.Display) *image.RGBA {
	if !s.Active() || !s.selectStream(m) {
		return nil
	}
	v := s.video
	wait := 0
	if !v.ready {
		wait = 1500
	}
	switch C.readFrame(v.pipe, (*C.uchar)(&v.frame.Pix[0]), C.int(m.Bounds.Dx()), C.int(m.Bounds.Dy()), C.int(wait)) {
	case 1:
		v.ready = true
	case 0:
		if !v.ready {
			return nil
		}
	default:
		return nil
	}
	return v.frame
}
