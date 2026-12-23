//go:build freerdp && cgo

package viewer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

type displayFeed struct {
	count    uint64
	received []Command
	failure  error
}

func (f *displayFeed) Poll(ctx context.Context) error {
	if f.count == 2 {
		return rdp.ErrStream
	}

	f.count++

	return ctx.Err()
}

func (f *displayFeed) Frame() *rdp.Screen { return &rdp.Screen{Generation: f.count} }

func (f *displayFeed) Input(generation uint64, event input.Event) error {
	f.received = append(f.received, Command{Generation: generation, Event: event})

	return f.failure
}

func TestSlowDisplay(t *testing.T) {
	desk := NewDesktop()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- desk.run(ctx, &displayFeed{}, nil) }()

	select {
	case err := <-done:
		if !errors.Is(err, rdp.ErrStream) {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("画面の読み出し待ちで通信処理が停止しました")
	}

	select {
	case frame := <-desk.Frames():
		if frame.Generation != 2 {
			t.Fatal("古い画像が残っています")
		}
	default:
		t.Fatal("最新の画像がありません")
	}
}

func TestDesktopOrder(t *testing.T) {
	desk := NewDesktop()
	feed := &displayFeed{}
	commands := make(chan Command, 2)
	down := Command{Generation: 1, Event: input.Event{Kind: "key", Code: "KeyA", Down: true}}
	release := down
	release.Event.Down = false
	commands <- down
	commands <- release
	close(commands)

	if err := desk.run(t.Context(), feed, commands); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if len(feed.received) != 2 || feed.received[0] != down || feed.received[1] != release {
		t.Fatal(feed.received)
	}
}

func TestDesktopError(t *testing.T) {
	commands := make(chan Command, 2)
	commands <- Command{}
	commands <- Command{}

	feed := &displayFeed{failure: rdp.ErrStream}
	if err := NewDesktop().run(t.Context(), feed, commands); !errors.Is(err, rdp.ErrStream) {
		t.Fatal(err)
	}

	if len(feed.received) != 1 {
		t.Fatal("送信失敗後も操作が続きました")
	}
}

func TestDesktopCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	commands := make(chan Command, 1)
	commands <- Command{}
	cancel()

	feed := &displayFeed{}
	if err := drain(ctx, feed, commands); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if len(feed.received) != 0 {
		t.Fatal("取り消し後に操作が届きました")
	}
}

func TestDesktopEnd(t *testing.T) {
	desk := NewDesktop()
	desk.frames <- &rdp.Screen{Generation: 1}
	desk.finish()

	if _, ok := <-desk.Frames(); ok {
		t.Fatal("終了した復旧画面の画像が残っています")
	}
}
