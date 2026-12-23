//go:build android

package input

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input/mobile"
)

type touch struct {
	keys  mobile.Keyboard
	start Event
	held  bool
}
type gesture struct {
	X, Y, ToX, ToY int
	Key            *mobile.Stroke
}

var queue struct {
	sync.Mutex
	pending []gesture
	last    time.Time
}

func Poll() string {
	queue.Lock()
	defer queue.Unlock()

	queue.last = time.Now()
	if len(queue.pending) == 0 {
		return ""
	}

	raw, _ := json.Marshal(queue.pending[0])
	queue.pending = queue.pending[1:]

	return string(raw)
}

func Halt() {
	queue.Lock()
	defer queue.Unlock()
	queue.pending = nil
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
	t.held = false
	t.keys = mobile.Keyboard{}
	queue.Lock()
	defer queue.Unlock()
	queue.pending = nil
}

func (t *touch) apply(event Event) bool {
	if event.Kind == keyEvent {
		key := t.keys.Press(mobile.Key{Code: event.Code, Down: event.Down})
		if key == nil {
			return true
		}

		return enqueue(gesture{Key: key})
	}

	if event.Kind != buttonEvent || event.Code != "left" {
		return true
	}

	if event.Down {
		t.start = event
		t.held = true

		return true
	}

	if !t.held {
		return true
	}

	t.held = false

	return enqueue(gesture{X: t.start.X, Y: t.start.Y, ToX: event.X, ToY: event.Y})
}

func enqueue(item gesture) bool {
	queue.Lock()
	defer queue.Unlock()

	const queueLimit = 32
	if len(queue.pending) >= queueLimit {
		return false
	}

	queue.pending = append(queue.pending, item)

	return true
}
