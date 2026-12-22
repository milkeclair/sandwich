//go:build linux && !android

package wayvnc

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func runtimeDir(t *testing.T) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("一般ユーザーのソケットを使用します")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", dir)
	return filepath.Join(dir, "sandwich-wayvnc.sock")
}

func listen(t *testing.T, path string) {
	t.Helper()
	socket, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.Close() })
}

func TestLocal(t *testing.T) {
	listen(t, runtimeDir(t))
	socket, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	conn, err := socket.Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
}

func TestSharedDirectory(t *testing.T) {
	path := runtimeDir(t)
	listen(t, path)
	if err := os.Chmod(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestSymlink(t *testing.T) {
	path := runtimeDir(t)
	listen(t, path+".alt")
	if err := os.Symlink(path+".alt", path); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestNoRuntime(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	if _, err := Open(); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestOtherUser(t *testing.T) {
	path := runtimeDir(t)
	listen(t, path)
	socket, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	conn, err := socket.Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := checkPeer(conn.(*net.UnixConn), 0); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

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
