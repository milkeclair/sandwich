package host

import (
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type command struct {
	Kind                     string
	Expired                  bool
	FPS                      int
	Screen, Generation, X, Y int
	Code                     string
	Down                     bool
}
type selection struct {
	Layout            capture.Layout
	Index, Generation int
}

func (s *selection) change(c command) bool {
	if c.Generation != s.Generation || c.Screen < 0 || c.Screen >= len(s.Layout) {
		return false
	}
	s.Index = c.Screen
	s.Generation++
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
	case "key", "wheel", "reset":
	default:
		return input.Event{}, false
	}
	return event, true
}
