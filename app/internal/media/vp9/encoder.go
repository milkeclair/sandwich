//go:build cgo && (windows || linux || (darwin && !ios))

// Package vp9 は各端末の画面を WebRTC 用の Profile 0 映像に圧縮します。
package vp9

/*
#cgo linux,!android LDFLAGS: -Wl,-Bstatic -lvpx -lyuv -Wl,-Bdynamic -lm
#cgo darwin,arm64 CFLAGS: -I${SRCDIR}/native/darwin-arm64/include
#cgo darwin,arm64 LDFLAGS: -L${SRCDIR}/native/darwin-arm64/lib -lvpx -lyuv -lm
#cgo darwin,amd64 CFLAGS: -I${SRCDIR}/native/darwin-amd64/include
#cgo darwin,amd64 LDFLAGS: -L${SRCDIR}/native/darwin-amd64/lib -lvpx -lyuv -lm
#cgo windows,amd64 CFLAGS: -I${SRCDIR}/native/windows-amd64/include
#cgo windows,amd64 LDFLAGS: -static -L${SRCDIR}/native/windows-amd64/lib -lvpx -lyuv -lm
#cgo android,arm64 CFLAGS: -I${SRCDIR}/native/android-arm64/include
#cgo android,arm64 LDFLAGS: -L${SRCDIR}/native/android-arm64/lib -lvpx -lyuv -lm

#include "encoder.h"
*/
import "C"

import (
	"time"
	"unsafe"
)

// Encoder は同一画面の差分を保持するため、同じ送信ループから使用する。
type Encoder struct {
	gpu accelerator
	rates
	codec         *C.Encoder
	width, height C.int
	force         C.int
	keyframeAt    time.Time
}

// Close は切り替え前の画面を次の差分に使わないよう参照画像を破棄する。
func (e *Encoder) Close() {
	e.gpu.close()
	if e.codec != nil {
		C.stop(e.codec)
	}
	*e = Encoder{}
}

func (e *Encoder) compress(options compression) []byte {
	fps, kbps := options.fps, options.kbps
	size, ok := dimensions(options.frame)
	if !ok || kbps < 500 || kbps > 50_000 || (fps != 10 && fps != 30 && fps != 60) {
		return nil
	}
	if out := options.output; out.X != 0 || out.Y != 0 {
		if out.X < 1 || out.Y < 1 || out.X > int(size.width) || out.Y > int(size.height) || size.stride != 4*size.width || options.bgra {
			return nil
		}
		size.width, size.height = C.int(out.X), C.int(out.Y)
	}
	if !e.configure(size, rates{fps: C.int(fps), kbps: C.uint(kbps)}) {
		return nil
	}

	e.refresh(options.now)

	return e.encode(size, options)
}

func (e *Encoder) encode(size layout, options compression) []byte {
	var length, keyframe C.int
	pixels, bgra, ok := e.prepare(size, options)
	if !ok {
		e.Close()
		return nil
	}
	data := C.encode(e.codec, pixels, size.stride, bgra, e.force, &length, &keyframe)
	if data == nil {
		e.Close()
		return nil
	}
	e.force = 0
	if keyframe != 0 {
		e.keyframeAt = options.now
	}

	return C.GoBytes(data, length)
}

type rates struct {
	fps  C.int
	kbps C.uint
}

func (e *Encoder) configure(size layout, rate rates) bool {
	fps, kbps := rate.fps, rate.kbps
	width, height := size.width, size.height
	if fps != e.fps || width != e.width || height != e.height {
		e.Close()
		e.codec = C.start(width, height, fps, kbps)
		if e.codec == nil {
			return false
		}
		e.fps = fps
		e.width, e.height = width, height
	} else if e.kbps != kbps {
		if C.adjust(e.codec, kbps) != 0 {
			e.Close()
			return false
		}
	}
	e.kbps = kbps

	return true
}

func (e *Encoder) prepare(size layout, options compression) (*C.uchar, C.int, bool) {
	var bgra C.int
	if options.bgra {
		bgra = 1
	}
	pixels := (*C.uchar)(unsafe.Pointer(&options.frame.Pix[0]))
	if options.conversion == nil && options.output.X == 0 {
		return pixels, bgra, true
	}
	start := time.Now()
	var converted bool
	if options.output.X != 0 {
		converted = e.gpu.convert(e, options.frame)
	} else {
		converted = C.convert(e.codec, pixels, size.stride, bgra) == 0
	}
	if options.conversion != nil {
		*options.conversion = time.Since(start)
	}
	return nil, bgra, converted
}
