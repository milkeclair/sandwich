//go:build linux && !android

// Package wayvnc は同じユーザーで起動したWayVNCの専用ソケットに接続する。
package wayvnc

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/sys/unix"
)

// Socket は一度の復旧受付で共有するWayVNCの接続先。
type Socket struct {
	file *os.File
}

// Open は受付中に同じパスが次の画面に使われても元のソケットを識別できるようにする。
func Open() (*Socket, error) {
	path, err := socketPath()
	if err != nil {
		return nil, err
	}

	fd, err := unix.Open(path, unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}

	socket := &Socket{file: os.NewFile(uintptr(fd), path)}
	if err := socket.Check(); err != nil {
		socket.Close()

		return nil, err
	}

	return socket, nil
}

// Close は進行中の中継が終了した後に呼ぶ。
func (s *Socket) Close() { _ = s.file.Close() }

// Check は受付中の画面が終了した場合もエラーを返す。
func (s *Socket) Check() error {
	path, err := socketPath()
	if err != nil {
		return err
	}

	current, err := os.Lstat(path)
	if err != nil {
		return err
	}

	pinned, err := s.file.Stat()
	if err != nil {
		return err
	}

	if current.Mode()&os.ModeSocket == 0 || !os.SameFile(current, pinned) {
		return os.ErrPermission
	}

	return s.probe()
}

func (s *Socket) probe() error {
	// 終了後もファイルが残る。ストリーム接続で監視するとWayVNCに毎秒
	// クライアントが現れるため、異なる型への接続をLinuxが拒むことを利用する。
	descriptor, err := unix.Socket(unix.AF_UNIX, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}

	defer func() { _ = unix.Close(descriptor) }()

	err = unix.Connect(descriptor, &unix.SockaddrUnix{Name: s.address()})
	if errors.Is(err, unix.EPROTOTYPE) {
		return nil
	}

	if err == nil {
		return os.ErrInvalid
	}

	return err
}

func (s *Socket) address() string {
	return "/proc/self/fd/" + strconv.FormatUint(uint64(s.file.Fd()), 10)
}

func socketPath() (string, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")

	uid := os.Geteuid()
	if uid == 0 || !filepath.IsAbs(dir) {
		return "", os.ErrPermission
	}

	var stat unix.Stat_t
	if err := unix.Lstat(dir, &stat); err != nil {
		return "", err
	}

	if stat.Mode&unix.S_IFMT != unix.S_IFDIR || stat.Mode&0o777 != 0o700 || int64(stat.Uid) != int64(uid) {
		return "", os.ErrPermission
	}

	path := filepath.Join(dir, "sandwich-wayvnc.sock")
	if err := unix.Lstat(path, &stat); err != nil {
		return "", err
	}

	if stat.Mode&unix.S_IFMT != unix.S_IFSOCK || int64(stat.Uid) != int64(uid) {
		return "", os.ErrPermission
	}

	return path, nil
}

// Dial はパスの再解決で別の画面に接続しないよう、保持した記述子を使う。
func (s *Socket) Dial(ctx context.Context) (net.Conn, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}

	path := s.address()
	var dialer net.Dialer

	conn, err := dialer.DialContext(ctx, "unix", path)
	if err != nil {
		return nil, err
	}

	// ソケットの検査後に待受プロセスが替わる場合もあるので、実際の接続相手を確認する。
	if err := checkPeer(conn, os.Geteuid()); err != nil {
		_ = conn.Close()

		return nil, err
	}

	if err := s.Check(); err != nil {
		_ = conn.Close()

		return nil, err
	}

	return conn, nil
}

func checkPeer(peer net.Conn, uid int) error {
	cred, err := credentials(peer)
	if err != nil {
		return err
	}

	if int64(cred.Uid) != int64(uid) {
		return os.ErrPermission
	}

	return nil
}

func credentials(peer net.Conn) (*unix.Ucred, error) {
	conn, valid := peer.(*net.UnixConn)
	if !valid {
		return nil, os.ErrInvalid
	}

	raw, err := conn.SyscallConn()
	if err != nil {
		return nil, err
	}

	var cred *unix.Ucred
	var lookup error

	if err := raw.Control(func(fd uintptr) {
		cred, lookup = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	}); err != nil {
		return nil, err
	}

	if lookup != nil {
		return nil, lookup
	}

	return cred, nil
}
