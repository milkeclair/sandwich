//go:build cgo && (windows || linux || (darwin && !ios))

package host

import (
	"image"
	"runtime"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/media/vp9"
)

type vp9Source struct {
	frame   func(capture.Display) *image.RGBA
	native  nativeCapture
	encoder vp9.Encoder
	scaler  vp9.Scaler
}

type nativeCapture interface {
	BGRA(capture.Display, image.Point) *image.RGBA
	Close()
}

func (s *vp9Source) reset() {
	s.encoder.Close()

	if s.native != nil {
		s.native.Close()
	}
}

func (s *vp9Source) keyframe() { s.encoder.RequestKeyframe() }

func (s *vp9Source) snapshot(display capture.Display, options captureOptions) ([]byte, time.Duration) {
	size, measured := options.size, options.measured

	before := time.Now()

	frame := s.acquire(display, size)
	start := time.Now()
	var conversion *time.Duration

	if measured != nil {
		measured.capture = start.Sub(before)
		conversion = &measured.convert
	}

	var output image.Point
	if runtime.GOOS == "darwin" && frame != nil && size.limit > 0 && size.limit < size.original {
		output = fit(frame.Rect.Size(), size.limit)
	} else {
		frame = s.scaler.Fit(frame, size.limit)
	}

	if frame == nil {
		return nil, 0
	}

	size.pixels = frame.Rect.Size()
	if output.X != 0 {
		size.pixels = output
	}

	const kilo = 1000
	encoded := s.encoder.Compress(frame, vp9.Options{Output: output, BGRA: s.native != nil, FPS: options.fps, Kbps: options.bps / kilo, Conversion: conversion})

	return encoded, time.Since(start)
}

func fit(size image.Point, limit int) image.Point {
	short := min(size.X, size.Y)
	if limit <= 0 || short <= limit {
		return size
	}

	return image.Pt((size.X*limit+short/2)/short, (size.Y*limit+short/2)/short)
}

func (s *vp9Source) acquire(display capture.Display, size *resolution) *image.RGBA {
	var frame *image.RGBA

	if s.native != nil {
		original := display.Bounds.Size()
		size.original = min(original.X, original.Y)
		frame = s.native.BGRA(display, fit(original, size.limit))
	} else {
		frame = s.frame(display)
	}

	if frame != nil && s.native == nil {
		size.original = min(frame.Rect.Dx(), frame.Rect.Dy())
	}

	return frame
}
