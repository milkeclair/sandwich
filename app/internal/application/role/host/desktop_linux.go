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
func (d *desktop) open(ctx context.Context) bool {
	if os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("XDG_SESSION_TYPE") != "wayland" {
		return true
	}
	s := portal.Open(ctx)
	if s == nil {
		return false
	}
	screens := s.Screens()
	if len(screens) != 1 {
		s.Close()
		return false
	}
	d.close = s.Close
	d.screens = s.Screens
	d.video = pipe{s}
	d.gate = input.Portal(s, screens[0].ID)
	return true
}
