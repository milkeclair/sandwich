//go:build linux && !android

package wayvnc

import (
	"context"
	"os"
	"time"

	"github.com/godbus/dbus/v5"
)

type seatSession struct {
	ID         string
	UID        uint32
	Name, Seat string
	Path       dbus.ObjectPath
}

// Watch は着信前の画面交代も検出する。接続時は別途WayVNCの実プロセスを照合する。
func (s *Socket) Watch(ctx context.Context, stop context.CancelFunc) error {
	if s.observer != nil || stop == nil {
		return os.ErrInvalid
	}

	const timeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, err := dbus.Connect(systemAddress)
	if err != nil {
		return err
	}

	bus := loginBus{conn}

	changes, err := bus.observe(ctx, bus.localScreen)
	if err != nil {
		_ = conn.Close()

		return err
	}

	s.observer = conn
	go s.watchSeat(changes, stop)

	return nil
}

func (s *Socket) watchSeat(changes <-chan *dbus.Signal, stop context.CancelFunc) {
	// 操作側の切断と違い、受付専用の監視が途切れると画面の継続を確認できない。
	// 受付を解放する前に新しい着信を拒否する。
	defer stop()
	defer s.retired.Store(true)
	s.observeChanges(changes)
}

func (bus loginBus) localScreen(ctx context.Context) (greeter, error) {
	var sessions []seatSession

	object := bus.Object(loginService, manager)
	if err := object.CallWithContext(ctx, loginService+".Manager.ListSessions", 0).Store(&sessions); err != nil {
		return greeter{}, err
	}

	session, err := localSession(sessions, os.Geteuid())
	if err != nil {
		return greeter{}, err
	}

	screen, err := bus.screen(ctx, session.Path, session.UID)
	if err != nil {
		return greeter{}, err
	}

	if screen.session.ID != session.ID || screen.seat.ID != session.Seat {
		return greeter{}, os.ErrPermission
	}

	return screen, nil
}

func localSession(sessions []seatSession, uid int) (seatSession, error) {
	var selected seatSession

	for _, session := range sessions {
		if session.Seat == "" || int64(session.UID) != int64(uid) {
			continue
		}

		// 着信前は相手のPIDを取得できないので、複数の候補から推測しない。
		if uid <= 0 || selected.ID != "" || session.ID == "" {
			return seatSession{}, os.ErrPermission
		}

		selected = session
	}

	if selected.ID == "" {
		return seatSession{}, os.ErrPermission
	}

	return selected, nil
}
