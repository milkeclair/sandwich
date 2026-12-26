//go:build !windows && (!darwin || !cgo || ios) && !android

package platform

import (
	"image"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func Screens() capture.Layout { return nil }

func NewReader() func(capture.Display) *image.RGBA {
	return func(capture.Display) *image.RGBA { return nil }
}
