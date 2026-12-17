//go:build android

package platform

import (
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"image"
	"sync"
)

var projection struct {
	sync.Mutex
	display capture.Display
	frame   []byte
}

func Publish(w, h int, data []byte) {
	projection.Lock()
	defer projection.Unlock()
	projection.display = capture.Display{ID: 1, Bounds: image.Rect(0, 0, w, h)}
	projection.frame = data
}
func Screens() capture.Layout {
	projection.Lock()
	defer projection.Unlock()
	if len(projection.frame) == 0 {
		return nil
	}
	return capture.Layout{projection.display}
}
func Snapshot(d capture.Display) []byte {
	projection.Lock()
	defer projection.Unlock()
	if d != projection.display {
		return nil
	}
	return projection.frame
}
