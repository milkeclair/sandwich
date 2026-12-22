package host

import (
	"slices"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type videoOptions struct {
	Enabled    bool
	FPS, Limit int
}

type coordinates struct {
	Screen, Generation, X, Y int
}

type keyState struct {
	Code string
	Down bool
}

type command struct {
	videoOptions
	coordinates
	keyState
	Kind    string
	Expired bool
}

type visibility struct {
	shown, focus bool
	first        func()
}

type selection struct {
	visibility
	Layout            capture.Layout
	Index, Generation int
}

func (s *Session) firstScreen(local string, screens capture.Layout, deadline *time.Timer, notify func(string, string)) selection {
	return selection{Layout: screens, Generation: 1, first: func() {
		deadline.Stop()

		if s.Displayed != nil {
			s.Displayed(local)
		}

		notify("active", "")
	}}
}

func (s *selection) change(cmd command) bool {
	if cmd.Generation != s.Generation || cmd.Screen < 0 || cmd.Screen >= len(s.Layout) {
		return false
	}

	s.focus = s.Index != cmd.Screen
	s.Index = cmd.Screen
	s.Generation++
	s.shown = false

	return true
}

func (s selection) event(cmd command) (input.Event, bool) {
	if cmd.Generation != s.Generation {
		return input.Event{}, false
	}

	event := input.Event{Monitor: s.Layout[s.Index].ID, Kind: cmd.Kind, Code: cmd.Code, Down: cmd.Down, Y: cmd.Y}
	switch cmd.Kind {
	case "move", "button":
		p, ok := s.Layout.Point(s.Index, cmd.X, cmd.Y)
		if !ok {
			return input.Event{}, false
		}

		event.X, event.Y = p.X, p.Y
	case "key", "wheel", resetInput:
	default:
		return input.Event{}, false
	}

	return event, true
}

func (f *output) control(cmd command, view *selection, desk desktop, apply func(input.Event)) string {
	screens := view.Layout

	if cmd.Kind == "alive" {
		apply(input.Event{Kind: "alive"})

		return ""
	}

	if cmd.Kind == "shown" {
		if view.shown || f.last == nil || cmd.Generation != view.Generation || cmd.Screen != view.Index {
			return ""
		}

		if !slices.Equal(screens, desk.screens()) {
			return end
		}

		view.shown = true
		if view.first != nil {
			view.first()
			view.first = nil
		}

		if view.focus {
			apply(input.Event{Kind: "focus", Monitor: screens[view.Index].ID})
		}

		return ""
	}

	if cmd.Kind == "select" {
		apply(input.Event{Kind: resetInput})

		if !view.shown || !validLimit(cmd.Limit) || !view.change(cmd) || !slices.Equal(screens, desk.screens()) {
			return end
		}

		f.load = pressure{}
		f.size = resolution{limit: cmd.Limit}
		f.last = nil
		f.metrics = nil
		f.video.reset()

		return ""
	}

	if !view.shown {
		return ""
	}

	event, ok := view.event(cmd)
	if !ok {
		return ""
	}

	// 次の描画より先に、旧配置で送られた入力が届くことがある。
	if event.Kind != resetInput && !slices.Equal(screens, desk.screens()) {
		return "画面構成が変わりました。再接続してください。"
	}

	if event.Kind == "button" && event.Down {
		apply(input.Event{Kind: "move", Monitor: event.Monitor, X: event.X, Y: event.Y})
	}

	apply(event)

	return ""
}
