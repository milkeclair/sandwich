//go:build linux && !android && cgo

package portal

import (
	"context"

	"github.com/godbus/dbus/v5"
)

const (
	shortcuts  = "org.freedesktop.portal.GlobalShortcuts."
	stopAction = "stop-sharing"
)

type shortcut struct {
	ID         string
	Properties options
}

// WatchStop は画面共有のイベントを消費しないよう、専用のセッションで停止操作だけを待つ。
func WatchStop(ctx context.Context, stop func()) {
	if stop == nil || ctx.Err() != nil {
		return
	}

	setup, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()

	session, failure := connect(setup)
	if failure != "" {
		return
	}

	defer session.Close()

	if session.create(setup, shortcuts) != "" {
		return
	}

	var owner string
	if session.bus.BusObject().CallWithContext(setup, "org.freedesktop.DBus.GetNameOwner", 0, service).Store(&owner) != nil || owner == "" {
		return
	}

	if !session.bindStop(setup) {
		return
	}

	if session.activated(ctx, owner) && ctx.Err() == nil {
		stop()
	}
}

func (s *Session) bindStop(ctx context.Context) bool {
	keys := []shortcut{{ID: stopAction, Properties: options{
		"description":       dbus.MakeVariant("Sandwich の画面共有を停止"),
		"preferred_trigger": dbus.MakeVariant("F12"),
	}}}
	result := s.request(ctx, call{method: shortcuts + "BindShortcuts", args: []any{s.handle, keys, ""}, opts: options{}})

	return bound(result["shortcuts"])
}

func bound(result dbus.Variant) bool {
	var keys []shortcut
	if result.Value() == nil || result.Store(&keys) != nil {
		return false
	}

	for _, key := range keys {
		if key.ID == stopAction {
			return true
		}
	}

	return false
}

func (s *Session) activated(ctx context.Context, owner string) bool {
	for {
		var signal *dbus.Signal

		select {
		case <-ctx.Done():
			return false
		case signal = <-s.events:
		}

		if signal == nil || signal.Name == "org.freedesktop.DBus.NameOwnerChanged" {
			return false
		}

		if signal.Sender != owner {
			continue
		}

		if signal.Path == s.handle && signal.Name == sessionClosed {
			return false
		}

		if s.isStop(signal) {
			return true
		}
	}
}

func (s *Session) isStop(signal *dbus.Signal) bool {
	return signal.Path == root && signal.Name == shortcuts+"Activated" && len(signal.Body) == 4 && signal.Body[0] == s.handle && signal.Body[1] == stopAction
}
