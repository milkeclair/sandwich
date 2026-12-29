//go:build windows && amd64 && !cgo

package platform

import (
	"image"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func NewReader() func(capture.Display) *image.RGBA {
	return func(capture.Display) *image.RGBA { return nil }
}

func cursorIcon(_ uintptr) string { return "" }
