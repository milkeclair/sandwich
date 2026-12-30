package host

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func TestHoldReleases(t *testing.T) {
	view := displays()
	view.shown = true
	var received input.Event
	frames := output{video: &video{}}
	target := controls{view: &view, apply: func(event input.Event) { received = event }}
	frames.suspended(command{Kind: visibilityInput}, target)

	if received.Kind != input.SuspendEvent {
		t.Fatal("入力を解放しなかった")
	}
}

func TestPausedInput(t *testing.T) {
	frames := output{}
	frames.paused.Store(true)

	if !frames.suspended(command{Kind: moveInput}, controls{}) {
		t.Fatal("休止中に移動を受理した")
	}
}

func TestPausedKeepalive(t *testing.T) {
	frames := output{}
	frames.paused.Store(true)

	if frames.suspended(command{Kind: aliveInput}, controls{}) {
		t.Fatal("生存確認を破棄した")
	}
}

func TestResumeKeyframe(t *testing.T) {
	view := displays()
	view.shown = true
	source := new(refreshSource)
	frames := output{video: &video{source: source}}
	frames.paused.Store(true)
	cmd := command{Kind: visibilityInput, Enabled: true}
	target := controls{view: &view}
	frames.suspended(cmd, target)
	frames.suspended(cmd, target)

	if source.requests != 1 || view.Generation != 1 || view.shown {
		t.Fatal("復帰時に一度だけ新しい画面を要求できない")
	}
}

func TestStaleVisibility(t *testing.T) {
	view := displays()
	view.Generation = 2
	frames := output{}
	frames.paused.Store(true)
	frames.suspended(command{Kind: visibilityInput, Enabled: true, Generation: 1}, controls{view: &view})

	if !frames.paused.Load() {
		t.Fatal("切替前の通知で復帰した")
	}
}
