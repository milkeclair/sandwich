//go:build android

package input

import (
	"encoding/json"
	"image"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input/mobile"
)

type touch struct{ keys mobile.Keyboard }

var queue struct {
	sync.Mutex
	pointer mobile.Pointer
	last    time.Time
}

func Poll(busy bool) string {
	queue.Lock()
	defer queue.Unlock()
	queue.last = time.Now()

	if busy {
		return ""
	}

	item, ok := queue.pointer.Next()
	if !ok {
		return ""
	}

	raw, _ := json.Marshal(item)

	return string(raw)
}

func Paste(value string) bool {
	queue.Lock()
	defer queue.Unlock()

	return !queue.last.IsZero() && queue.pointer.Paste(value)
}

func Halt() {
	queue.Lock()
	defer queue.Unlock()
	queue.pointer = mobile.Pointer{}
	queue.last = time.Time{}
}

func newDevice() device { return &touch{} }

func (*touch) foreground() uint32 { return 1 }

func (*touch) safe() bool {
	queue.Lock()
	defer queue.Unlock()

	return len(platform.Screens()) == 1 && time.Since(queue.last) < time.Second
}

func (t *touch) release() {
	t.keys = mobile.Keyboard{}
	queue.Lock()
	defer queue.Unlock()
	queue.pointer.Reset()
}

func (t *touch) apply(event Event) bool {
	queue.Lock()
	defer queue.Unlock()

	switch event.Kind {
	case keyEvent:
		if TouchOnly.Load() {
			return true
		}

		if value, ok := punctuation(event.Code); ok {
			return !event.Down || queue.pointer.Key(&mobile.Stroke{Code: string(value)})
		}

		return queue.pointer.Key(t.keys.Press(mobile.Key{Code: event.Code, Down: event.Down}))
	case "move":
		return queue.pointer.Move(image.Pt(event.X, event.Y))
	case buttonEvent:
		if event.Code == "right" && event.Down {
			return queue.pointer.Hold(image.Pt(event.X, event.Y))
		}

		if event.Code == "left" {
			return queue.pointer.Button(image.Pt(event.X, event.Y), event.Down)
		}
	case "wheel":
		return queue.pointer.Wheel(event.Y)
	}

	return true
}
