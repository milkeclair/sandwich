package host

import (
	"context"
	"slices"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func TestQueuedKeys(t *testing.T) {
	incoming := make(chan command, 2)
	incoming <- command{Kind: "key", Down: true}
	incoming <- command{Kind: "key", Down: false}
	var keys []command
	beforeFrame(incoming, func(cmd command) string {
		keys = append(keys, cmd)

		return ""
	})

	if !slices.Equal(keys, []command{{Kind: "key", Down: true}, {Kind: "key", Down: false}}) {
		t.Fatalf("描画前のキー押下と解放の順序が不正です %v", keys)
	}
}

func TestNewMotion(t *testing.T) {
	incoming := make(chan command, 1)
	incoming <- command{Kind: "move", X: 1}
	beforeFrame(incoming, func(cmd command) string {
		if cmd == (command{Kind: "move", X: 1}) {
			incoming <- command{Kind: "move", X: 2}
		}

		return ""
	})

	select {
	case next := <-incoming:
		if next.X != 2 {
			t.Fatal("先に届いた移動が未処理です")
		}
	default:
		t.Fatal("描画開始後に届いた移動まで処理しました")
	}
}

func TestInvalidSwitch(t *testing.T) {
	view := displays()
	view.shown = true
	frames := output{}
	incoming := make(chan command, 2)
	incoming <- command{Kind: "select", Screen: len(view.Layout)}
	incoming <- command{Kind: "key"}

	var events inputLog
	reason := beforeFrame(incoming, func(cmd command) string {
		return frames.control(cmd, controls{view: &view, apply: events.record})
	})

	for _, event := range events {
		if event.Kind == "key" {
			t.Fatal("画面切替の失敗後にキーを処理しました")
		}
	}

	if reason != end {
		t.Fatal("切断理由が失われました")
	}
}

func TestCanceledFrame(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	frames := output{}
	if frames.draw(ctx, frameTarget{view: displays()}) != end {
		t.Fatal("入力処理中に切断した後も画面を取得しました")
	}
}

type inputLog []input.Event

func (log *inputLog) record(event input.Event) { *log = append(*log, event) }

func (log inputLog) kinds() []string {
	var kinds []string
	for _, event := range log {
		kinds = append(kinds, event.Kind)
	}

	return kinds
}
