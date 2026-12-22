//go:build linux && !android

package wayvnc

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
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
	conn, err := Dial(t.Context())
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
	if _, err := Dial(t.Context()); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestSymlink(t *testing.T) {
	path := runtimeDir(t)
	listen(t, path+".alt")
	if err := os.Symlink(path+".alt", path); err != nil {
		t.Fatal(err)
	}
	if _, err := Dial(t.Context()); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestNoRuntime(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	if _, err := Dial(t.Context()); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}

func TestOtherUser(t *testing.T) {
	path := runtimeDir(t)
	listen(t, path)
	conn, err := Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := checkPeer(conn.(*net.UnixConn), 0); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
}
