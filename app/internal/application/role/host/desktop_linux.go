//go:build linux && !android && cgo

package host

import (
	"context"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/portal"
)

type pipe struct {
	*vp9Source
	*portal.Session
}

func (d *desktop) open(ctx context.Context) string {
	if os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("XDG_SESSION_TYPE") != "wayland" {
		return noWayland
	}

	session, failure := portal.Open(ctx, portal.Resume{Local: d.local, Restore: d.restore, Allowed: input.CanRestore})
	if session == nil {
		return failure
	}

	screens := session.Screens()
	if len(screens) == 0 {
		session.Close()

		return noScreen
	}

	d.close = session.Close
	d.screens = session.Screens
	d.video = pipe{&vp9Source{frame: session.Frame}, session}

	return ""
}

func (d *desktop) activate(ctx context.Context, screens capture.Layout) string {
	if ctx.Err() != nil {
		return end
	}

	stream, ok := d.video.(pipe)
	if !ok {
		return ""
	}

	session := stream.Session
	if !session.Active() {
		return noScreen
	}

	if _, virtual := session.Output(screens[0].ID); virtual {
		if session.ReadFrame(ctx, screens[0]) == nil || ctx.Err() != nil {
			return noFrame
		}
	}

	gate, release, failure := input.Portal(ctx, session)
	if gate == nil {
		return failure
	}

	d.close = func() { release(); session.Close() }
	d.gate = gate

	if d.disconnect != nil {
		go portal.WatchStop(ctx, d.disconnect)
	}

	return ""
}
