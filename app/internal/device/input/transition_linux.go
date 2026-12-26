//go:build linux && !android && cgo

package input

import (
	"context"
	"os"

	"github.com/godbus/dbus/v5"
)

const (
	managerPath      = "/org/freedesktop/login1"
	managerInterface = "org.freedesktop.login1.Manager"
	loginService     = "org.freedesktop.login1"
	sessionInterface = "org.freedesktop.login1.Session"
	changedSignal    = "org.freedesktop.DBus.Properties.PropertiesChanged"
	busService       = "org.freedesktop.DBus"
	busPath          = "/org/freedesktop/DBus"
)

type sessionWatch struct {
	id      string
	path    dbus.ObjectPath
	changes chan *dbus.Signal
}

func (d *wayland) onDesktop(ctx context.Context) bool {
	bus := loginBus{d.system}
	if d.watch.changes == nil {
		path := selfSession
		if d.native != nil {
			path = autoSession
		}

		if !d.watch.start(ctx, bus, path) {
			return false
		}
	}

	return bus.properties(ctx, d.watch.path).authorized(d.watch.id, os.Getuid()) && d.watch.current()
}

func (w *sessionWatch) start(parent context.Context, bus loginBus, path dbus.ObjectPath) bool {
	props := bus.properties(parent, path)
	sessionID := os.Getenv("XDG_SESSION_ID")

	if sessionID == "" && path == selfSession {
		sessionID, _ = props["Id"].Value().(string)
	}

	if !props.authorized(sessionID, os.Getuid()) {
		return false
	}

	ctx, cancel := context.WithTimeout(parent, queryTimeout)
	defer cancel()
	manager := bus.Object(loginService, managerPath)
	var actual dbus.ObjectPath

	if manager.CallWithContext(ctx, managerInterface+".GetSession", 0, sessionID).Store(&actual) != nil || !actual.IsValid() || actual == "/" {
		return false
	}

	changes := bus.watchSession(ctx, actual, sessionID)
	if changes == nil {
		return false
	}

	*w = sessionWatch{id: sessionID, path: actual, changes: changes}

	return true
}

func (bus loginBus) watchSession(ctx context.Context, path dbus.ObjectPath, sessionID string) chan *dbus.Signal {
	const capacity = 16
	changes := make(chan *dbus.Signal, capacity)
	bus.Signal(changes)

	// ログイン管理の再起動後に同じセッションが復元されても、監視が途切れた間の入力は引き継がない。
	err := bus.AddMatchSignalContext(ctx,
		dbus.WithMatchSender(busService),
		dbus.WithMatchObjectPath(busPath),
		dbus.WithMatchInterface(busService),
		dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, loginService),
	)
	if err != nil {
		bus.RemoveSignal(changes)

		return nil
	}

	err = bus.AddMatchSignalContext(ctx,
		dbus.WithMatchSender(loginService),
		dbus.WithMatchObjectPath(path),
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchMember("PropertiesChanged"),
		dbus.WithMatchArg(0, sessionInterface),
	)
	if err != nil {
		bus.RemoveSignal(changes)

		return nil
	}

	// 終了時にはActiveの変更が通知されず、セッションだけが消える場合がある。
	err = bus.AddMatchSignalContext(ctx,
		dbus.WithMatchSender(loginService),
		dbus.WithMatchObjectPath(managerPath),
		dbus.WithMatchInterface(managerInterface),
		dbus.WithMatchMember("SessionRemoved"),
		dbus.WithMatchArg(0, sessionID),
	)
	if err != nil {
		bus.RemoveSignal(changes)

		return nil
	}

	return changes
}

// 前面から外れて元に戻ると、最新の状態だけでは切り替え前の入力を区別できない。
func (w *sessionWatch) current() bool {
	for w.id != "" {
		select {
		case signal := <-w.changes:
			if signal == nil || w.ended(signal) {
				w.id = ""
			}
		default:
			return true
		}
	}

	return false
}

func (w *sessionWatch) ended(signal *dbus.Signal) bool {
	if signal.Path == busPath && signal.Name == busService+".NameOwnerChanged" {
		var name, previous, current string

		return dbus.Store(signal.Body, &name, &previous, &current) != nil || name == loginService
	}

	if signal.Path == managerPath && signal.Name == managerInterface+".SessionRemoved" {
		var id string
		var path dbus.ObjectPath

		return dbus.Store(signal.Body, &id, &path) != nil || (id == w.id && path == w.path)
	}

	return signal.Path == w.path && signal.Name == changedSignal && interrupted(signal)
}

func interrupted(signal *dbus.Signal) bool {
	var name string
	var changed attributes
	var invalid []string

	if dbus.Store(signal.Body, &name, &changed, &invalid) != nil || name != sessionInterface {
		return true
	}

	for _, key := range invalid {
		switch key {
		case "Active", "LockedHint", "State", "Seat":
			return true
		}
	}

	return changed.invalidLogin()
}

func (props attributes) invalidLogin() bool {
	if active, ok := props["Active"]; ok && active.Value() != true {
		return true
	}

	if locked, ok := props["LockedHint"]; ok && locked.Value() != false {
		return true
	}

	if activity, ok := props["State"]; ok && activity.Value() != "active" {
		return true
	}

	_, moved := props["Seat"]

	return moved
}
