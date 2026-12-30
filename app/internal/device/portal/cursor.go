//go:build linux && !android && cgo

package portal

import (
	"context"

	"github.com/godbus/dbus/v5"
)

const embeddedMode = uint32(2)

func (s *Session) embedCursor(ctx context.Context, opts options) bool {
	var modes dbus.Variant

	call := s.desktop.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.portal.ScreenCast", "AvailableCursorModes")
	if call.Store(&modes) != nil {
		return false
	}

	return selectCursor(opts, modes)
}

func selectCursor(opts options, modes dbus.Variant) bool {
	available, ok := modes.Value().(uint32)
	if !ok || available&embeddedMode == 0 {
		return false
	}

	opts["cursor_mode"] = dbus.MakeVariant(embeddedMode)

	return true
}
