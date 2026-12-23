//go:build linux && !android

package main

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

// Waybar が停止していると非表示にした画面を戻せない。
func trayAvailable() bool {
	bus, err := dbus.SessionBus()
	if err != nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var present bool
	call := bus.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher")

	return call.Store(&present) == nil && present
}
