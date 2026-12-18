//go:build linux && !android && cgo

package input

import (
	"context"
	"os"
	"time"

	"github.com/godbus/dbus/v5"
)

type login struct {
	ID, Kind               string
	User                   uint32
	Active, Remote, Locked bool
}

func (l login) matches(id string, uid uint32) bool {
	return id != "" && l.ID == id && l.User == uid && l.Kind == "wayland" && l.Active && !l.Remote && !l.Locked
}

// ユーザーサービスから起動されたプロセスには session/self がない。
// logindのデスクトップと起動元のセッションが一致する場合だけ操作を許可する。
func unlocked(bus *dbus.Conn) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	obj := bus.Object("org.freedesktop.login1", "/org/freedesktop/login1/session/auto")
	var props map[string]dbus.Variant
	if obj.CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", 0, "org.freedesktop.login1.Session").Store(&props) != nil {
		return false
	}
	return authorized(props, os.Getenv("XDG_SESSION_ID"), uint32(os.Getuid()))
}

func authorized(props map[string]dbus.Variant, id string, uid uint32) bool {
	var owner struct {
		UID  uint32
		Path dbus.ObjectPath
	}
	current := login{}
	if props["User"].Value() == nil || props["User"].Store(&owner) != nil {
		return false
	}
	current.User = owner.UID
	current.ID, _ = props["Id"].Value().(string)
	current.Kind, _ = props["Type"].Value().(string)
	current.Active, _ = props["Active"].Value().(bool)
	var ok bool
	current.Remote, ok = props["Remote"].Value().(bool)
	if !ok {
		return false
	}
	current.Locked, ok = props["LockedHint"].Value().(bool)
	return ok && current.matches(id, uid)
}
