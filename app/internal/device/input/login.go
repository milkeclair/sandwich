//go:build linux && !android && cgo

package input

import (
	"context"
	"os"
	"time"

	"github.com/godbus/dbus/v5"
)

type account struct {
	ID   string
	User uint32
}

type login struct {
	account
	Kind string

	Active, Remote, Locked bool
}

func (l login) matches(id string, uid int) bool {
	return id != "" && l.ID == id && int64(l.User) == int64(uid) && l.Kind == "wayland" && l.Active && !l.Remote && !l.Locked
}

const (
	queryTimeout                 = 250 * time.Millisecond
	selfSession  dbus.ObjectPath = "/org/freedesktop/login1/session/self"
	autoSession  dbus.ObjectPath = "/org/freedesktop/login1/session/auto"
)

type attributes map[string]dbus.Variant

type loginBus struct{ *dbus.Conn }

// ログイン画面の照合と同じく、起動元が指定したバスに承認やロックの判定を任せない。
func connectLogin() (*dbus.Conn, error) {
	return dbus.Connect("unix:path=/run/dbus/system_bus_socket")
}

func (bus loginBus) properties(parent context.Context, path dbus.ObjectPath) attributes {
	ctx, cancel := context.WithTimeout(parent, queryTimeout)
	defer cancel()
	session := bus.Object(loginService, path)

	var props map[string]dbus.Variant
	if session.CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", 0, sessionInterface).Store(&props) != nil {
		return nil
	}

	return props
}

// ユーザーサービスでは session/self がないため、起動元のIDと照合する。
func unlocked(ctx context.Context, bus *dbus.Conn) bool {
	return loginBus{bus}.properties(ctx, autoSession).authorized(os.Getenv("XDG_SESSION_ID"), os.Getuid())
}

// 起動元のIDがない場合、別セッションも返せる auto は使わない。
func localSession(ctx context.Context, bus *dbus.Conn) bool {
	props := loginBus{bus}.properties(ctx, selfSession)

	id := os.Getenv("XDG_SESSION_ID")
	if id == "" {
		id, _ = props["Id"].Value().(string)
	}

	return props.authorized(id, os.Getuid())
}

func (props attributes) active() bool {
	class, _ := props["Class"].Value().(string)

	activity, _ := props["State"].Value().(string)
	if class != "user" || activity != "active" {
		return false
	}

	// 現地の画面がログイン待ちでも、座席のないセッションは Active=true になり得る。
	var seat struct {
		ID   string
		Path dbus.ObjectPath
	}
	if props["Seat"].Value() == nil || props["Seat"].Store(&seat) != nil {
		return false
	}

	if seat.ID == "" || !seat.Path.IsValid() || seat.Path == "/" {
		return false
	}

	return true
}

func (props attributes) authorized(sessionID string, uid int) bool {
	if !props.active() {
		return false
	}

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
	var present bool

	current.Remote, present = props["Remote"].Value().(bool)
	if !present {
		return false
	}

	current.Locked, present = props["LockedHint"].Value().(bool)

	return present && current.matches(sessionID, uid)
}

// CanGrant はログイン画面やロック画面からの復旧許可の変更を拒否する。
func CanGrant() bool {
	bus, err := connectLogin()
	if err != nil {
		return false
	}

	defer func() { _ = bus.Close() }()

	return loginBus{bus}.properties(context.Background(), autoSession).canGrant(os.Getenv("XDG_SESSION_ID"), os.Getuid())
}

func (props attributes) canGrant(id string, uid int) bool {
	return uid != 0 && props.authorized(id, uid)
}
