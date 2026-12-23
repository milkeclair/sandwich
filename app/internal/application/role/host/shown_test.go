package host

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func TestBeforeDisplay(t *testing.T) {
	view := displays()
	view.Generation = 1
	frames := output{last: []byte{1}}
	frames.control(command{Kind: "key", Generation: 1, Down: true}, controls{view: &view, screens: nil, apply: func(input.Event) {
		t.Fatal("初回描画前にキーを反映した")
	}})
}

func TestEarlyDisplay(t *testing.T) {
	view := displays()
	view.Generation = 1
	frames := output{}
	frames.control(command{Kind: "shown", Generation: 1}, controls{view: &view, screens: nil, apply: func(input.Event) {}})
	frames.last = []byte{1}
	frames.control(command{Kind: "wheel", Generation: 1}, controls{view: &view, screens: nil, apply: func(input.Event) {
		t.Fatal("映像送信前の通知で入力を再開した")
	}})
}

func TestOldDisplay(t *testing.T) {
	view := displays()
	view.change(coordinates{Screen: 1})
	frames := output{last: []byte{1}}
	frames.control(command{Kind: "shown", Screen: 1, Generation: 0}, controls{view: &view, screens: nil, apply: func(input.Event) {}})
	frames.control(command{Kind: "key", Generation: 1}, controls{view: &view, screens: nil, apply: func(input.Event) {
		t.Fatal("以前の描画通知でキーが届いた")
	}})
}

func TestWrongDisplay(t *testing.T) {
	view := displays()
	view.change(coordinates{Screen: 1})
	frames := output{last: []byte{1}}
	frames.control(command{Kind: "shown", Screen: 0, Generation: 1}, controls{view: &view, screens: nil, apply: func(input.Event) {}})
	frames.control(command{Kind: "wheel", Generation: 1}, controls{view: &view, screens: nil, apply: func(input.Event) {
		t.Fatal("別モニターの通知で入力が再開した")
	}})
}

func TestSwitchDisplay(t *testing.T) {
	view := displays()
	view.Generation = 1
	desk := desktop{screens: func() capture.Layout { return view.Layout }}
	source, _ := newSource()
	frames := output{last: []byte{1}, video: &video{source: source}}
	var events inputLog
	apply := events.record
	frames.control(command{Kind: "shown", Generation: 1}, controls{view: &view, screens: desk.screens, apply: apply})
	frames.control(command{Kind: "select", Screen: 1, Generation: 1}, controls{view: &view, screens: desk.screens, apply: apply})
	frames.control(command{Kind: "key", Generation: 2}, controls{view: &view, screens: desk.screens, apply: apply})
	frames.control(command{Kind: "alive"}, controls{view: &view, screens: desk.screens, apply: apply})
	frames.last = []byte{2}
	frames.control(command{Kind: "shown", Screen: 1, Generation: 2}, controls{view: &view, screens: desk.screens, apply: apply})
	frames.control(command{Kind: "key", Generation: 2}, controls{view: &view, screens: desk.screens, apply: apply})

	if !slices.Equal(events.kinds(), []string{"reset", "alive", "focus", "key"}) {
		t.Fatal("切り替え前後の入力順", events)
	}
}

func TestDisplayLayout(t *testing.T) {
	view := displays()
	view.Generation = 1
	desk := desktop{screens: func() capture.Layout { return view.Layout[:1] }}
	frames := output{last: []byte{1}}

	reason := frames.control(command{Kind: "shown", Generation: 1}, controls{view: &view, screens: desk.screens, apply: func(input.Event) {}})
	if reason != end {
		t.Fatal("画面構成が変わった後も操作を受け付けている")
	}
}

func TestFirstDisplay(t *testing.T) {
	deadline := time.NewTimer(connectTimeout)
	defer deadline.Stop()
	var calls int
	host := Session{}
	view := host.firstScreen(testID, initialView{screens: displays().Layout, deadline: deadline, notify: func(kind, _ string) {
		if kind == "active" {
			calls++
		}
	}})
	desk := desktop{screens: func() capture.Layout { return view.Layout }}
	frames := output{}

	apply := func(input.Event) {}
	frames.control(command{Kind: "shown", Generation: 1}, controls{view: &view, screens: desk.screens, apply: apply})

	if calls != 0 {
		t.Fatal("映像送信前に操作開始を通知した")
	}

	frames.last = []byte{1}
	frames.control(command{Kind: "shown", Generation: 1}, controls{view: &view, screens: desk.screens, apply: apply})

	if calls != 1 {
		t.Fatal("初回描画の完了を通知しなかった")
	}

	view.change(coordinates{Screen: 1, Generation: 1})
	frames.control(command{Kind: "shown", Generation: 2, Screen: 1}, controls{view: &view, screens: desk.screens, apply: apply})

	if calls != 1 {
		t.Fatal("画面変更で操作開始を再通知した")
	}
}

func TestDisplayDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deadline := time.NewTimer(connectTimeout)
		defer deadline.Stop()
		host := Session{}
		view := host.firstScreen(testID, initialView{screens: displays().Layout, deadline: deadline, notify: func(string, string) {}})
		frames := output{last: []byte{1}}
		desk := desktop{screens: func() capture.Layout { return view.Layout }}
		frames.control(command{Kind: "shown", Generation: 1}, controls{view: &view, screens: desk.screens, apply: func(input.Event) {}})
		time.Sleep(connectTimeout + time.Second)

		select {
		case <-deadline.C:
			t.Fatal("操作開始後も初回表示期限が残っている")
		default:
		}
	})
}

func TestPendingDisplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deadline := time.NewTimer(connectTimeout)
		defer deadline.Stop()
		host := Session{}
		view := host.firstScreen(testID, initialView{screens: displays().Layout, deadline: deadline, notify: func(string, string) {}})
		frames := output{last: []byte{1}}
		frames.control(command{Kind: "alive"}, controls{view: &view, screens: nil, apply: func(input.Event) {}})
		frames.control(command{Kind: "shown", Generation: 1, Screen: 1}, controls{view: &view, screens: nil, apply: func(input.Event) {}})
		time.Sleep(connectTimeout + time.Second)

		select {
		case <-deadline.C:
		default:
			t.Fatal("生存確認や別の画面の通知で初回表示期限が解除された")
		}
	})
}

func TestDisplayedSession(t *testing.T) {
	deadline := time.NewTimer(connectTimeout)
	defer deadline.Stop()
	var displayed string
	host := Session{Displayed: func(local string) { displayed = local }}
	view := host.firstScreen(testID, initialView{screens: displays().Layout, deadline: deadline, notify: func(kind, _ string) {
		if kind == "active" && displayed != testID {
			t.Fatal("再試行回数を戻す前に操作を開始した")
		}
	}})
	frames := output{last: []byte{1}}
	desk := desktop{screens: func() capture.Layout { return view.Layout }}
	frames.control(command{Kind: "shown", Generation: 1}, controls{view: &view, screens: desk.screens, apply: func(input.Event) {}})

	if displayed != testID {
		t.Fatal("表示した接続が異なる", displayed)
	}
}
