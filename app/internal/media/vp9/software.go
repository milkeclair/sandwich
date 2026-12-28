//go:build cgo && (windows || linux)

package vp9

import "image"

type accelerator struct{}

func (*accelerator) close() {}

func (*accelerator) convert(*Encoder, *image.RGBA) bool { return false }
