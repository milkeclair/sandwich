//go:build !android

package platform

import (
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/media/codec"
	"time"
)

func Snapshot(screen capture.Display) ([]byte, time.Duration) {
	frame := Frame(screen)
	start := time.Now()
	data := codec.Encode(frame)
	return data, time.Since(start)
}
