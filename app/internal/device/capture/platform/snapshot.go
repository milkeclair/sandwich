//go:build !android

package platform

import (
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/media/codec"
)

func Snapshot(screen capture.Display) []byte { return codec.Encode(Frame(screen)) }
