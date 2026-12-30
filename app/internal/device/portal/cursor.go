//go:build linux && !android && cgo

package portal

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/input/virtual"

	"github.com/godbus/dbus/v5"
)

const embeddedMode = uint32(2)

func (s *Session) cursorMode(ctx context.Context, opts options, hypr bool) (bool, bool) {
	var modes dbus.Variant

	call := s.desktop.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.portal.ScreenCast", "AvailableCursorModes")
	if call.Store(&modes) != nil {
		return false, false
	}

	const hidden = uint32(1)

	available, _ := modes.Value().(uint32)
	if hypr && available&hidden != 0 && virtual.SupportsCursor() {
		opts["cursor_mode"] = dbus.MakeVariant(hidden)

		return false, true
	}

	return selectCursor(opts, modes), false
}

func selectCursor(opts options, modes dbus.Variant) bool {
	available, ok := modes.Value().(uint32)
	if !ok || available&embeddedMode == 0 {
		return false
	}

	opts["cursor_mode"] = dbus.MakeVariant(embeddedMode)

	return true
}

func (s *Session) setCursor(embedded, independent bool) {
	for index, display := range s.layout {
		opts := &s.layout[index].Portal

		opts.EmbeddedCursor = embedded
		if name, ok := s.outputs[display.ID]; independent && ok {
			opts.Cursor = &virtual.Cursor{Name: name}
		}
	}
}
