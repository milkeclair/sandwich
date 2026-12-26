//go:build linux && !android

package wayvnc

import (
	"errors"
	"os"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestLocalSeat(t *testing.T) {
	screen := seatSession{ID: "8", UID: 100, Seat: "seat0", Path: "/session"}
	sessions := []seatSession{{ID: "1", UID: 100}, {ID: "4", UID: 102, Seat: "seat1"}, screen}

	if got, err := localSession(sessions, 100); err != nil || got != screen {
		t.Fatal("画面を持つ本人のセッションが見つかりません", got, err)
	}
}

func TestAmbiguousSeat(t *testing.T) {
	sessions := []seatSession{{ID: "1", UID: 100, Seat: "seat0"}, {ID: "2", UID: 100, Seat: "seat1"}}
	if _, err := localSession(sessions, 100); !errors.Is(err, os.ErrPermission) {
		t.Fatal("複数の候補から画面を推測しました", err)
	}
}

func TestOtherSeat(t *testing.T) {
	sessions := []seatSession{{ID: "1", UID: 102, Seat: "seat0"}}
	if _, err := localSession(sessions, 100); !errors.Is(err, os.ErrPermission) {
		t.Fatal("別の利用者の画面で受付を続けました", err)
	}
}

func TestSeatLost(t *testing.T) {
	socket := waitingSocket(t)
	changes := make(chan *dbus.Signal)
	close(changes)
	socket.watchSeat(changes, func() {})

	if !errors.Is(socket.Check(), os.ErrPermission) {
		t.Fatal("受付の監視が終了しても画面を利用できます")
	}
}

func TestSeatHandoff(t *testing.T) {
	socket := waitingSocket(t)
	changes := make(chan *dbus.Signal, 1)
	changes <- &dbus.Signal{Name: loginService + ".Manager.SessionRemoved"}
	close(changes)

	var ended error
	socket.watchSeat(changes, func() { ended = socket.Check() })

	if !errors.Is(ended, os.ErrPermission) {
		t.Fatal("旧画面への着信を拒否する前に受付を解放しました", ended)
	}
}
