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
func properties(bus *dbus.Conn) map[string]dbus.Variant {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	obj := bus.Object("org.freedesktop.login1", "/org/freedesktop/login1/session/auto")
	var props map[string]dbus.Variant
	if obj.CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", 0, "org.freedesktop.login1.Session").Store(&props) != nil {
		return nil
	}
	return props
}

func unlocked(bus *dbus.Conn) bool {
	return authorized(properties(bus), os.Getenv("XDG_SESSION_ID"), uint32(os.Getuid()))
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

// CanGrant はログイン画面やロック画面からの復旧許可の変更を拒否する。
func CanGrant() bool {
	bus, err := dbus.ConnectSystemBus()
	if err != nil {
		return false
	}
	defer func() { _ = bus.Close() }()
	return canGrant(properties(bus), os.Getenv("XDG_SESSION_ID"), uint32(os.Getuid()))
}

func canGrant(props map[string]dbus.Variant, id string, uid uint32) bool {
	class, _ := props["Class"].Value().(string)
	return uid != 0 && class == "user" && authorized(props, id, uid)
}
