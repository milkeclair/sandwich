//go:build linux && !android

// Package wayvnc は同じユーザーで起動したWayVNCの専用ソケットに接続する。
package wayvnc

import (
	"context"
	"net"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Dial は操作側からアドレスやポートを受け取らない。
func Dial(ctx context.Context) (net.Conn, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	uid := os.Geteuid()
	if uid == 0 || !filepath.IsAbs(dir) {
		return nil, os.ErrPermission
	}
	var stat unix.Stat_t
	if err := unix.Lstat(dir, &stat); err != nil {
		return nil, err
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFDIR || stat.Mode&0o777 != 0o700 || stat.Uid != uint32(uid) {
		return nil, os.ErrPermission
	}
	path := filepath.Join(dir, "sandwich-wayvnc.sock")
	if err := unix.Lstat(path, &stat); err != nil {
		return nil, err
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFSOCK || stat.Uid != uint32(uid) {
		return nil, os.ErrPermission
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", path)
	if err != nil {
		return nil, err
	}
	// ソケットの検査後に待受プロセスが替わる場合もあるので、実際の接続相手を確認する。
	if err := checkPeer(conn.(*net.UnixConn), uint32(uid)); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func checkPeer(conn *net.UnixConn, uid uint32) error {
	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var cred *unix.Ucred
	var lookup error
	if err := raw.Control(func(fd uintptr) {
		cred, lookup = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	}); err != nil {
		return err
	}
	if lookup != nil {
		return lookup
	}
	if cred.Uid != uid {
		return os.ErrPermission
	}
	return nil
}
