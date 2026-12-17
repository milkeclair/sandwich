//go:build android

package input

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type touch struct {
	start Event
	held  bool
}
type gesture struct{ X, Y, ToX, ToY int }

var mobile struct {
	sync.Mutex
	pending []gesture
	last    time.Time
}

func Poll() string {
	mobile.Lock()
	defer mobile.Unlock()
	mobile.last = time.Now()
	if len(mobile.pending) == 0 {
		return ""
	}
	raw, _ := json.Marshal(mobile.pending[0])
	mobile.pending = mobile.pending[1:]
	return string(raw)
}

func Halt() {
	mobile.Lock()
	defer mobile.Unlock()
	mobile.pending = nil
	mobile.last = time.Time{}
}
func newDevice() device           { return &touch{} }
func (*touch) foreground() uint32 { return 1 }
func (*touch) safe() bool {
	mobile.Lock()
	defer mobile.Unlock()
	return len(platform.Screens()) == 1 && time.Since(mobile.last) < time.Second
}

func (t *touch) release() {
	t.held = false
	mobile.Lock()
	defer mobile.Unlock()
	mobile.pending = nil
}

func (t *touch) apply(e Event) bool {
	if e.Kind != "button" || e.Code != "left" {
		return true
	}
	if e.Down {
		t.start = e
		t.held = true
		return true
	}
	if !t.held {
		return true
	}
	t.held = false
	mobile.Lock()
	defer mobile.Unlock()
	if len(mobile.pending) >= 8 {
		return false
	}
	mobile.pending = append(mobile.pending, gesture{t.start.X, t.start.Y, e.X, e.Y})
	return true
}
