//go:build linux && !android

package wayvnc

import (
	"context"
	"net"
	"os"
	"slices"

	"github.com/godbus/dbus/v5"
)

type guarded struct {
	net.Conn
	socket  *Socket
	bus     *dbus.Conn
	process *os.File
}

func (bus loginBus) observe(ctx context.Context, lookup func(context.Context) (greeter, error)) (chan *dbus.Signal, error) {
	screen, err := lookup(ctx)
	if err != nil {
		return nil, err
	}

	const capacity = 16

	changes := make(chan *dbus.Signal, capacity)
	bus.Signal(changes)

	if err := bus.subscribe(ctx, screen); err != nil {
		return nil, err
	}

	// 購読開始までに画面が切り替わる場合があるため、接続相手を再照合する。
	verified, err := lookup(ctx)
	if err != nil || verified != screen {
		return nil, os.ErrPermission
	}

	// 監視開始後に前面から外れて元に戻った場合も以前の接続を渡さない。
	for {
		select {
		case signal := <-changes:
			if changed(signal) {
				return nil, os.ErrPermission
			}
		default:
			return changes, nil
		}
	}
}

func (bus loginBus) subscribe(ctx context.Context, screen greeter) error {
	err := bus.AddMatchSignalContext(ctx,
		dbus.WithMatchSender(loginService),
		dbus.WithMatchObjectPath(screen.seat.Path),
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchMember("PropertiesChanged"),
		dbus.WithMatchArg(0, seatInterface),
	)
	if err != nil {
		return err
	}

	err = bus.AddMatchSignalContext(ctx,
		dbus.WithMatchSender(loginService),
		dbus.WithMatchObjectPath(manager),
		dbus.WithMatchInterface(loginService+".Manager"),
		dbus.WithMatchMember("SessionRemoved"),
		dbus.WithMatchArg(0, screen.session.ID),
	)
	if err != nil {
		return err
	}

	return bus.AddMatchSignalContext(ctx,
		dbus.WithMatchSender("org.freedesktop.DBus"),
		dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, loginService),
	)
}

func (conn *guarded) CloseWrite() error {
	socket, ok := conn.Conn.(*net.UnixConn)
	if !ok {
		return os.ErrInvalid
	}

	return socket.CloseWrite()
}

func (conn *guarded) Close() error {
	err := conn.Conn.Close()
	_ = conn.process.Close()
	_ = conn.bus.Close()

	return err
}

func (conn *guarded) monitor(changes <-chan *dbus.Signal) {
	defer func() { _ = conn.Close() }()

	conn.socket.observeChanges(changes)
}

func (s *Socket) observeChanges(changes <-chan *dbus.Signal) {
	// 通常の切断でもバスを閉じる。画面交代の通知があるときだけ受付を終了する。
	for signal := range changes {
		if changed(signal) {
			s.retired.Store(true)

			return
		}
	}
}

func changed(signal *dbus.Signal) bool {
	if signal == nil || signal.Name != "org.freedesktop.DBus.Properties.PropertiesChanged" {
		return true
	}

	var (
		name    string
		values  map[string]dbus.Variant
		invalid []string
	)
	if dbus.Store(signal.Body, &name, &values, &invalid) != nil || name != seatInterface {
		return true
	}

	_, found := values["ActiveSession"]

	return found || slices.Contains(invalid, "ActiveSession")
}
