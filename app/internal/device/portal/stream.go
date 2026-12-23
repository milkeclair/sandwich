//go:build linux && !android && cgo

package portal

/*
#cgo pkg-config: libpipewire-0.3
#cgo LDFLAGS: -Wl,-Bstatic -lyuv -Wl,-Bdynamic -lm
#include "stream.h"
*/
import "C"

import (
	"context"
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

const firstDescriptor = 3

var initPipeWire = sync.OnceFunc(func() { C.pw_init(nil, nil) })

func openStream(fd int, display capture.Display) *stream {
	initPipeWire()
	owned, err := unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, firstDescriptor)
	if err != nil {
		return nil
	}
	pipe := C.start(C.int(owned), C.uint(display.ID))
	if pipe == nil {
		return nil
	}
	return &stream{pipe: pipe, frame: image.NewRGBA(display.Bounds)}
}

func (video *stream) close() { C.stop(video.pipe) }

func (s *Session) Frame(display capture.Display) *image.RGBA {
	return s.ReadFrame(context.Background(), display)
}

func (s *Session) ReadFrame(ctx context.Context, display capture.Display) *image.RGBA {
	if !s.Active() || !s.selectStream(ctx, display) {
		return nil
	}
	video := s.video
	wait := 0
	if !video.ready {
		wait = 1500
	}
	switch C.readFrame(video.pipe, (*C.uchar)(&video.frame.Pix[0]), C.int(display.Bounds.Dx()), C.int(display.Bounds.Dy()), C.int(wait)) {
	case 1:
		video.ready = true
	case 0:
		if !video.ready {
			return nil
		}
	default:
		return nil
	}
	return video.frame
}
