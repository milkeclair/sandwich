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
	"math"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/capture"

	"golang.org/x/sys/unix"
)

type stream struct {
	pipe          *C.Screen
	frame         *image.RGBA
	width, height C.int
	ready         bool
}

const firstDescriptor = 3

var initPipeWire = sync.OnceFunc(func() { C.pw_init(nil, nil) })

func openStream(socket int, display capture.Display) *stream {
	width, height := display.Bounds.Dx(), display.Bounds.Dy()
	if display.Bounds.Empty() || width <= 0 || height <= 0 || width > 8192 || height > 8192 {
		return nil
	}

	initPipeWire()
	owned, err := unix.FcntlInt(uintptr(socket), unix.F_DUPFD_CLOEXEC, firstDescriptor)
	if err != nil {
		return nil
	}
	if owned < 0 || owned > math.MaxInt32 {
		_ = unix.Close(owned)
		return nil
	}

	descriptor := C.int(owned)
	pipe := C.start(descriptor, C.uint(display.ID))
	if pipe == nil {
		return nil
	}
	return &stream{pipe: pipe, width: C.int(width), height: C.int(height), frame: image.NewRGBA(display.Bounds)}
}

func (video *stream) close() { C.stop(video.pipe) }

func (s *Session) closeVideo() {
	if s.video != nil {
		s.video.close()
		s.video = nil
	}
}

func (s *Session) Frame(display capture.Display) *image.RGBA {
	return s.ReadFrame(context.Background(), display)
}

func (s *Session) ReadFrame(ctx context.Context, display capture.Display) *image.RGBA {
	source := s.source(display.ID)
	if !s.Active() || !source.selectStream(ctx, display) {
		return nil
	}
	if s.current != nil && s.current != source {
		s.current.closeVideo()
	}
	s.current = source

	return source.video.read()
}

// Preview は選択中のストリームを閉じずに、共有を許可された別のノードを一度だけ読み取る。
func (s *Session) Preview(ctx context.Context, display capture.Display) *image.RGBA {
	source := s.source(display.ID)
	video := projection{layout: source.layout}
	isolated := Session{desktop: source.desktop, handle: source.handle, projection: video}
	if !isolated.selectStream(ctx, display) {
		return nil
	}

	defer isolated.video.close()
	if ctx.Err() != nil {
		return nil
	}

	const waitMs = 100

	return isolated.video.receive(waitMs)
}

func (video *stream) read() *image.RGBA {
	var wait C.int
	if !video.ready {
		wait = 1500
	}
	return video.receive(wait)
}

func (video *stream) receive(wait C.int) *image.RGBA {
	switch C.readFrame(video.pipe, (*C.uchar)(&video.frame.Pix[0]), video.width, video.height, wait) {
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
