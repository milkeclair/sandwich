package host

import (
	"slices"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func TestBeforeDisplay(t *testing.T) {
	view := displays()
	view.Generation = 1
	frames := output{last: []byte{1}}
	frames.control(command{Kind: "key", Generation: 1, Down: true}, &view, desktop{}, func(input.Event) {
		t.Fatal("初回描画前にキーを反映した")
	})
}

func TestEarlyDisplay(t *testing.T) {
	view := displays()
	view.Generation = 1
	frames := output{}
	frames.control(command{Kind: "shown", Generation: 1}, &view, desktop{}, func(input.Event) {})
	frames.last = []byte{1}
	frames.control(command{Kind: "wheel", Generation: 1}, &view, desktop{}, func(input.Event) {
		t.Fatal("映像送信前の通知で入力を再開した")
	})
}

func TestOldDisplay(t *testing.T) {
	view := displays()
	view.change(command{Screen: 1})
	frames := output{last: []byte{1}}
	frames.control(command{Kind: "shown", Screen: 1, Generation: 0}, &view, desktop{}, func(input.Event) {})
	frames.control(command{Kind: "key", Generation: 1}, &view, desktop{}, func(input.Event) {
		t.Fatal("以前の描画通知でキーが届いた")
	})
}

func TestWrongDisplay(t *testing.T) {
	view := displays()
	view.change(command{Screen: 1})
	frames := output{last: []byte{1}}
	frames.control(command{Kind: "shown", Screen: 0, Generation: 1}, &view, desktop{}, func(input.Event) {})
	frames.control(command{Kind: "wheel", Generation: 1}, &view, desktop{}, func(input.Event) {
		t.Fatal("別モニターの通知で入力が再開した")
	})
}

func TestSwitchDisplay(t *testing.T) {
	view := displays()
	view.Generation = 1
	desk := desktop{screens: func() capture.Layout { return view.Layout }}
	source, _ := newSource()
	frames := output{last: []byte{1}, video: &video{source: source}}
	var events []string
	apply := func(event input.Event) { events = append(events, event.Kind) }
	frames.control(command{Kind: "shown", Generation: 1}, &view, desk, apply)
	frames.control(command{Kind: "select", Screen: 1, Generation: 1}, &view, desk, apply)
	frames.control(command{Kind: "key", Generation: 2}, &view, desk, apply)
	frames.control(command{Kind: "alive"}, &view, desk, apply)
	frames.last = []byte{2}
	frames.control(command{Kind: "shown", Screen: 1, Generation: 2}, &view, desk, apply)
	frames.control(command{Kind: "key", Generation: 2}, &view, desk, apply)
	if !slices.Equal(events, []string{"reset", "alive", "focus", "key"}) {
		t.Fatal("切り替え前後の入力順", events)
	}
}

func TestDisplayLayout(t *testing.T) {
	view := displays()
	view.Generation = 1
	desk := desktop{screens: func() capture.Layout { return view.Layout[:1] }}
	frames := output{last: []byte{1}}
	reason := frames.control(command{Kind: "shown", Generation: 1}, &view, desk, func(input.Event) {})
	if reason != end {
		t.Fatal("画面構成が変わった後も操作を受け付けている")
	}
}
