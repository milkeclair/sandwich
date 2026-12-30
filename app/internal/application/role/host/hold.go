package host

import (
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

const visibilityInput = "visibility"

type suspension struct {
	paused atomic.Bool
}

// 休止中も相手の生存確認と共有終了、端末失効の処理は継続する。
func (f *output) suspended(cmd command, target controls) bool {
	if cmd.Kind != visibilityInput {
		return f.paused.Load() && cmd.Kind != aliveInput
	}

	view := target.view
	if cmd.Generation != view.Generation || cmd.Screen != view.Index || cmd.Enabled != f.paused.Load() {
		return true
	}

	if cmd.Enabled {
		f.wake(view)
	} else if view.shown {
		f.pause(target)
	}

	return true
}

func (f *output) pause(target controls) {
	f.paused.Store(true)
	target.apply(input.Event{Kind: input.SuspendEvent})
	f.cursor.stop()
	f.text.mirror = nil
	f.video.preview.discard()
	f.sender.stop()
	f.sender.wait = nil
	f.sender.packets = nil
	f.pending = false
}

func (f *output) wake(view *selection) {
	// 休止前の入力や表示完了通知を再使用しない。
	view.Generation++
	view.shown = false
	f.last = nil
	f.sent = time.Time{}
	f.cadence = cadence{}
	f.sender.load = pressure{}
	f.video.keyframe()
	f.paused.Store(false)
}
