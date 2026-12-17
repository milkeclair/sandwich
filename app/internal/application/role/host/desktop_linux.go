//go:build linux && !android && cgo

package host

import (
	"context"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/portal"
)

type pipe struct{ *portal.Session }

func (p pipe) snapshot(m capture.Display) ([]byte, time.Duration) { return p.Snapshot(m) }
func (p pipe) reset()                                             {}
func (d *desktop) open(ctx context.Context) string {
	if os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("XDG_SESSION_TYPE") != "wayland" {
		return ""
	}
	s, failure := portal.Open(ctx)
	if s == nil {
		return failure
	}
	screens := s.Screens()
	if len(screens) == 0 {
		s.Close()
		return noScreen
	}
	if _, virtual := s.Output(screens[0].ID); virtual {
		if data, _ := s.Snapshot(screens[0]); len(data) == 0 || ctx.Err() != nil {
			s.Close()
			return noFrame
		}
	}
	gate, release, failure := input.Portal(s, screens)
	if gate == nil {
		s.Close()
		return failure
	}
	d.close = func() { release(); s.Close() }
	d.screens = s.Screens
	d.video = pipe{s}
	d.gate = gate
	return ""
}
