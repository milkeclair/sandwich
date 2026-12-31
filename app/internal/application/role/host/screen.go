package host

import (
	"image"
	"slices"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type visibility struct {
	shown, focus bool
	first        func()
}

type selection struct {
	visibility
	Layout            capture.Layout
	Index, Generation int
}

type initialView struct {
	screens  capture.Layout
	deadline *time.Timer
	notify   func(string, string)
}

func (s *Session) firstScreen(local string, initial initialView) selection {
	return selection{Layout: initial.screens, Generation: 1, first: func() {
		initial.deadline.Stop()

		if s.Displayed != nil {
			s.Displayed(local)
		}

		initial.notify("active", "")
	}}
}

func (s *selection) change(cmd coordinates) bool {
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
	if cmd.Relative {
		return relativeEvent(event, cmd)
	}

	switch cmd.Kind {
	case moveInput, buttonInput:
		p, ok := s.Layout.Point(s.Index, image.Pt(cmd.X, cmd.Y))
		if !ok {
			return input.Event{}, false
		}

		event.X, event.Y = p.X, p.Y
	case "key", wheelInput, resetInput:
	default:
		return input.Event{}, false
	}

	return event, true
}

type controls struct {
	view    *selection
	screens func() capture.Layout
	apply   func(input.Event)
}

func (f *output) control(cmd command, target controls) string {
	switch cmd.Kind {
	case aliveInput:
		target.apply(input.Event{Kind: aliveInput})

		return ""
	case shownInput:
		return f.confirm(cmd.coordinates, target)
	case "select":
		return f.selectScreen(screenChange{position: cmd.coordinates, limit: cmd.Limit, fixed: cmd.Fixed}, target)
	case "playback":
		if target.view.shown && cmd.Generation == target.view.Generation && cmd.Screen == target.view.Index && cmd.FPS >= 0 && cmd.FPS <= fastFPS {
			f.sender.load.rendered = &cmd.FPS
		}

		return ""
	case "refresh":
		if target.view.shown && cmd.Generation == target.view.Generation && cmd.Screen == target.view.Index {
			f.video.request(target.view.Index)
		}

		return ""
	default:
		reason := target.dispatch(cmd, &f.moves)
		f.cursor.confirm(cmd, *target.view)

		return reason
	}
}

func (f *output) confirm(cmd coordinates, target controls) string {
	view, apply := target.view, target.apply
	screens := view.Layout

	if view.shown || f.last == nil || cmd.Generation != view.Generation || cmd.Screen != view.Index {
		return ""
	}

	if !slices.Equal(screens, target.screens()) {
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

type screenChange struct {
	fixed    bool
	position coordinates
	limit    int
}

func (f *output) selectScreen(change screenChange, target controls) string {
	view, apply := target.view, target.apply
	screens := view.Layout

	apply(input.Event{Kind: resetInput})

	if !view.shown || !validLimit(change.limit) || !view.change(change.position) || !slices.Equal(screens, target.screens()) {
		return end
	}

	f.cursor.stop()
	f.video.preview.discard()
	f.sender.load = pressure{}
	f.size = resolution{limit: change.limit, fixed: change.fixed}
	f.last = nil
	f.metrics = nil
	f.moves.stop()
	f.video.reset()

	return ""
}

func (target controls) dispatch(cmd command, moves *moveReport) string {
	view, apply := target.view, target.apply
	screens := view.Layout

	event, ok := moves.resolve(cmd, *view)
	if !ok {
		return ""
	}

	// 次の描画より先に、旧配置で送られた入力が届くことがある。
	if event.Kind != resetInput && !slices.Equal(screens, target.screens()) {
		return "画面構成が変わりました。再接続してください。"
	}

	if event.Kind == buttonInput && event.Down && !event.Relative {
		moves.count("moveBeforeClick")
		apply(input.Event{Kind: moveInput, Monitor: event.Monitor, X: event.X, Y: event.Y})
	}

	apply(event)

	return ""
}
