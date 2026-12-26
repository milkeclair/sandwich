//go:build cgo && (windows || linux || (darwin && !ios))

package host

import (
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/media/vp9"
)

type vp9Source struct {
	frame   func(capture.Display) *image.RGBA
	encoder vp9.Encoder
	scaler  vp9.Scaler
}

func newSource() (source, string) { return &vp9Source{frame: platform.NewReader()}, "VP9" }

func (s *vp9Source) reset() { s.encoder.Close() }

func (s *vp9Source) keyframe() { s.encoder.RequestKeyframe() }

func (s *vp9Source) snapshot(display capture.Display, options captureOptions) ([]byte, time.Duration) {
	size, measured := options.size, options.measured

	var before time.Time
	if measured != nil {
		before = time.Now()
	}

	frame := s.frame(display)
	start := time.Now()
	var conversion *time.Duration

	if measured != nil {
		measured.capture = start.Sub(before)
		conversion = &measured.convert
	}

	if frame != nil {
		size.original = min(frame.Rect.Dx(), frame.Rect.Dy())
	}

	frame = s.scaler.Fit(frame, size.limit)
	if frame == nil {
		return nil, 0
	}

	size.pixels = frame.Rect.Size()
	const kilo = 1000
	encoded := s.encoder.Compress(frame, vp9.Options{FPS: options.fps, Kbps: options.bps / kilo, Conversion: conversion})

	return encoded, time.Since(start)
}
