//go:build linux && !android

package wayvnc

import (
	"errors"
	"net"
	"os"
	"testing"
	"time"
)

func TestReplaced(t *testing.T) {
	path := runtimeDir(t)
	listen(t, path)

	socket, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	listen(t, path)

	if _, err := socket.Dial(t.Context()); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestRemoved(t *testing.T) {
	path := runtimeDir(t)
	listen(t, path)

	socket, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if err := socket.Check(); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestExited(t *testing.T) {
	path := runtimeDir(t)

	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}

	listener.SetUnlinkOnClose(false)

	socket, err := Open()
	if err != nil {
		_ = listener.Close()
		t.Fatal(err)
	}
	defer socket.Close()

	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	if err := socket.Check(); err == nil {
		t.Fatal("終了した画面のソケットが残ると復旧受付が継続しました")
	}
}

func TestCheckNoClient(t *testing.T) {
	path := runtimeDir(t)

	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = listener.Close() }()

	socket, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()

	if err := socket.Check(); err != nil {
		t.Fatal(err)
	}

	if err := listener.SetDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}

	client, err := listener.AcceptUnix()
	if client != nil {
		_ = client.Close()
	}

	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("監視で接続が発生しました", err)
	}
}
