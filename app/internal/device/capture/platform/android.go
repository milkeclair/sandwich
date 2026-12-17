//go:build android

package platform

import (
	"image"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

var projection struct {
	sync.Mutex
	display capture.Display
	frame   []byte
	elapsed time.Duration
}

func Publish(w, h int, data []byte, elapsed time.Duration) {
	projection.Lock()
	defer projection.Unlock()
	projection.display = capture.Display{ID: 1, Bounds: image.Rect(0, 0, w, h)}
	projection.frame = data
	projection.elapsed = elapsed
}

func Screens() capture.Layout {
	projection.Lock()
	defer projection.Unlock()
	if len(projection.frame) == 0 {
		return nil
	}
	return capture.Layout{projection.display}
}

func Snapshot(d capture.Display) ([]byte, time.Duration) {
	projection.Lock()
	defer projection.Unlock()
	if d != projection.display {
		return nil, 0
	}
	return projection.frame, projection.elapsed
}
