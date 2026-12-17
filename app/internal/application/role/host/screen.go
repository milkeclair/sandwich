package host

import (
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type command struct {
	Kind                     string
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
func (s selection) event(c command) (input.Event, bool) {
	if c.Generation != s.Generation {
		return input.Event{}, false
	}
	e := input.Event{Kind: c.Kind, Code: c.Code, Down: c.Down, Y: c.Y}
	switch c.Kind {
	case "move", "button":
		p, ok := s.Layout.Point(s.Index, c.X, c.Y)
		if !ok {
			return input.Event{}, false
		}
		e.X, e.Y = p.X, p.Y
	case "key":
		e.Monitor = s.Layout[s.Index].ID
	case "wheel", "reset":
	default:
		return input.Event{}, false
	}
	return e, true
}
