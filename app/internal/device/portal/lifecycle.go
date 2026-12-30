//go:build linux && !android && cgo

package portal

import (
	"context"

	"github.com/godbus/dbus/v5"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

const sessionClosed = "org.freedesktop.portal.Session.Closed"

func (s *Session) Active() bool {
	if !s.active() {
		return false
	}

	for _, other := range s.extra {
		if !other.active() {
			return false
		}
	}

	return true
}

func (s *Session) active() bool {
	if !s.bus.Connected() {
		return false
	}

	for {
		select {
		case signal := <-s.events:
			if signal == nil || signal.Name == "org.freedesktop.DBus.NameOwnerChanged" || signal.Path == s.handle && signal.Name == sessionClosed {
				_ = s.bus.Close()

				return false
			}
		default:
			return true
		}
	}
}

func (s *Session) Screens() capture.Layout {
	if !s.Active() {
		return nil
	}

	return s.screens()
}

func (s *Session) screens() capture.Layout {
	if s.all != nil {
		return s.all
	}

	return s.layout
}

func (s *Session) Notify(method string, args ...any) bool {
	ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
	defer cancel()

	return s.desktop.CallWithContext(ctx, remote+"Notify"+method, 0, append([]any{s.handle, options{}}, args...)...).Err == nil
}

func (s *Session) Close() {
	for _, other := range s.extra {
		other.Close()
	}

	if s.handle != "" && s.bus.Connected() {
		s.bus.Object(service, s.handle).Call("org.freedesktop.portal.Session.Close", dbus.FlagNoReplyExpected)
	}

	_ = s.bus.Close()

	s.closeVideo()
}
