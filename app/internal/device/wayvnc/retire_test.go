//go:build linux && !android

package wayvnc

import (
	"errors"
	"os"
	"testing"

	"github.com/godbus/dbus/v5"
)

func waitingSocket(t *testing.T) *Socket {
	t.Helper()
	listen(t, runtimeDir(t))

	socket, err := Open()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(socket.Close)

	return socket
}

func TestSessionEnd(t *testing.T) {
	socket := waitingSocket(t)
	changes := make(chan *dbus.Signal, 1)
	changes <- &dbus.Signal{Name: loginService + ".Manager.SessionRemoved"}
	close(changes)
	socket.observeChanges(changes)

	if !errors.Is(socket.Check(), os.ErrPermission) {
		t.Fatal("画面が終了しても復旧受付が残りました")
	}
}

func TestViewerEnd(t *testing.T) {
	socket := waitingSocket(t)
	changes := make(chan *dbus.Signal)
	close(changes)
	socket.observeChanges(changes)

	if err := socket.Check(); err != nil {
		t.Fatal("操作側の切断で復旧受付まで停止しました", err)
	}
}
