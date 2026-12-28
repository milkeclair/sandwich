//go:build cgo && (windows || linux)

package vp9

import "image"

type accelerator struct{}

func (*accelerator) close() {}

func (*accelerator) convert(_ *Encoder, _ *image.RGBA) bool { return false }
