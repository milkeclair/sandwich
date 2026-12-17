//go:build !windows

package platform

import (
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"image"
)

func Screens() capture.Layout           { return nil }
func Frame(capture.Display) *image.RGBA { return nil }
