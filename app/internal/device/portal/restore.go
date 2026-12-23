//go:build linux && !android && cgo

package portal

import (
	"context"

	"github.com/godbus/dbus/v5"
)

const (
	restoreVersion = 4
	untilRevoked   = uint32(2)
)

func (s *Session) persistent(ctx context.Context) bool {
	var version dbus.Variant
	err := s.desktop.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.portal.ScreenCast", "version").Store(&version)
	number, ok := version.Value().(uint32)

	return err == nil && ok && number >= restoreVersion
}

func (selection Selection) sources() options {
	opts := options{"types": dbus.MakeVariant(uint32(1)), "multiple": dbus.MakeVariant(true)}
	if selection.Save == nil {
		return opts
	}

	opts["persist_mode"] = dbus.MakeVariant(untilRevoked)
	if selection.Token != "" {
		opts["restore_token"] = dbus.MakeVariant(selection.Token)
	}

	return opts
}

func (selection Selection) remember(ctx context.Context, granted options) bool {
	token, _ := granted["restore_token"].Value().(string)

	return selection.Save == nil || token == "" || selection.Save(ctx, token) == nil
}
