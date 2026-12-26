//go:build android

package platform

import (
	"image"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/projection"
)

var Projection projection.Stream

func Screens() capture.Layout { return Projection.Screens() }

func NewReader() func(capture.Display) *image.RGBA { return Projection.Frame }
