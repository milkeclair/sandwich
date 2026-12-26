//go:build linux && !android

package wayvnc

import (
	"context"
	"net"
	"os"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"
)

const (
	// 環境変数で差し替えられたバスに画面の所有者を問い合わせない。
	systemAddress = "unix:path=/run/dbus/system_bus_socket"
	loginService  = "org.freedesktop.login1"
	manager       = "/org/freedesktop/login1"
	seatInterface = loginService + ".Seat"
)

type reference struct {
	ID   string
	Path dbus.ObjectPath
}

type greeter struct {
	session reference
	seat    reference
}

type loginBus struct{ *dbus.Conn }

type properties map[string]dbus.Variant

// DialGreeter は復旧接続を現地のログイン画面だけに制限する。
func (s *Socket) DialGreeter(ctx context.Context) (net.Conn, error) {
	conn, err := s.Dial(ctx)
	if err != nil {
		return nil, err
	}

	watched, err := s.protect(ctx, conn)
	if err != nil {
		_ = conn.Close()

		return nil, err
	}

	return watched, nil
}

func (s *Socket) protect(ctx context.Context, conn net.Conn) (net.Conn, error) {
	cred, err := credentials(conn)
	if err != nil {
		return nil, err
	}

	bus, err := dbus.Connect(systemAddress)
	if err != nil {
		return nil, err
	}

	login := loginBus{bus}

	changes, err := login.observe(ctx, func(run context.Context) (greeter, error) {
		return login.foreground(run, cred)
	})
	if err != nil {
		_ = bus.Close()

		return nil, err
	}

	process, err := peerProcess(conn)
	if err != nil {
		_ = bus.Close()

		return nil, err
	}

	watched := &guarded{socket: s, Conn: conn, bus: bus, process: process}
	go watched.watchExit()
	go watched.monitor(changes)

	return watched, nil
}

func (bus loginBus) foreground(ctx context.Context, cred *unix.Ucred) (greeter, error) {
	if cred.Pid <= 0 || cred.Uid == 0 {
		return greeter{}, os.ErrPermission
	}

	var path dbus.ObjectPath

	object := bus.Object(loginService, manager)
	if err := object.CallWithContext(ctx, loginService+".Manager.GetSessionByPID", 0, uint32(cred.Pid)).Store(&path); err != nil {
		return greeter{}, err
	}

	return bus.screen(ctx, path, cred.Uid)
}

func (bus loginBus) screen(ctx context.Context, path dbus.ObjectPath, uid uint32) (greeter, error) {
	if !path.IsValid() || path == "/" {
		return greeter{}, os.ErrPermission
	}

	var values map[string]dbus.Variant

	session := bus.Object(loginService, path)
	if err := session.CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", 0, loginService+".Session").Store(&values); err != nil {
		return greeter{}, err
	}

	screen, ok := properties(values).identify(path, uid)
	if !ok {
		return greeter{}, os.ErrPermission
	}

	return bus.active(ctx, screen)
}

func (bus loginBus) active(ctx context.Context, screen greeter) (greeter, error) {
	var selected dbus.Variant

	seat := bus.Object(loginService, screen.seat.Path)
	if err := seat.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, seatInterface, "ActiveSession").Store(&selected); err != nil {
		return greeter{}, err
	}

	var active reference
	if selected.Value() == nil || selected.Store(&active) != nil || active != screen.session {
		return greeter{}, os.ErrPermission
	}

	return screen, nil
}

func (props properties) identify(path dbus.ObjectPath, uid uint32) (greeter, bool) {
	if props["Class"].Value() != "greeter" || props["Service"].Value() != "greetd-greeter" || props["Remote"].Value() != false {
		return greeter{}, false
	}

	if props["Active"].Value() != true || props["State"].Value() != "active" {
		return greeter{}, false
	}

	var owner struct {
		UID  uint32
		Path dbus.ObjectPath
	}
	if props["User"].Value() == nil || props["User"].Store(&owner) != nil || owner.UID != uid {
		return greeter{}, false
	}

	var seat reference
	if props["Seat"].Value() == nil || props["Seat"].Store(&seat) != nil || seat.ID == "" || !seat.Path.IsValid() || seat.Path == "/" {
		return greeter{}, false
	}

	sessionID, _ := props["Id"].Value().(string)

	return greeter{session: reference{sessionID, path}, seat: seat}, sessionID != ""
}
