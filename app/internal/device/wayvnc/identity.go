//go:build linux && !android

package wayvnc

import (
	"context"
	"net"
	"os"

	"golang.org/x/sys/unix"
)

const (
	identityVersion byte = 1
	verified        byte = 2
)

func identifyWriter(conn *net.UnixConn) error {
	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}

	var option error

	if err := raw.Control(func(fd uintptr) {
		option = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_PASSCRED, 1)
		if option == nil {
			option = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_PASSPIDFD, 1)
		}
	}); err != nil {
		return err
	}

	return option
}

// VerifyService はOSが登録サービスとして起動した応答元を照合する。
func VerifyService(ctx context.Context, conn *net.UnixConn) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if conn == nil || os.Geteuid() == 0 {
		return os.ErrPermission
	}

	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	if err := identifyWriter(conn); err != nil {
		return err
	}

	if _, err := conn.Write([]byte{identityVersion}); err != nil {
		return err
	}

	if err := expectService(ctx, conn, identityVersion); err != nil {
		return err
	}

	if _, err := conn.Write([]byte{identityVersion}); err != nil {
		return err
	}

	// 登録側も応答の送信元を確認するまで、相互照合を完了と扱わない。
	return expectService(ctx, conn, verified)
}

func expectService(ctx context.Context, conn *net.UnixConn, expected byte) error {
	reply, err := readService(ctx, conn)
	if err != nil {
		return err
	}

	if reply != expected {
		return os.ErrPermission
	}

	return ctx.Err()
}

// verifyGreeter は指定の所有者と現在のログイン画面の両方を確認する。
// 同一グループの別ユーザーや、同じ所有者の別セッションは対象外。
func verifyGreeter(ctx context.Context, conn *net.UnixConn, uid int) (net.Conn, error) {
	if conn == nil || uid <= 0 || os.Geteuid() == 0 || uid == os.Geteuid() {
		return nil, os.ErrPermission
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := checkPeer(conn, uid); err != nil {
		return nil, err
	}

	watched, err := new(Socket).protect(ctx, conn)
	if err != nil {
		return nil, err
	}

	if err := confirmGreeter(ctx, conn); err != nil {
		_ = watched.Close()

		return nil, err
	}

	return watched, nil
}

func confirmGreeter(ctx context.Context, conn *net.UnixConn) error {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	var version [1]byte
	if _, err := conn.Read(version[:]); err != nil {
		return err
	}

	if version[0] != identityVersion {
		return os.ErrPermission
	}

	if err := identifyWriter(conn); err != nil {
		return err
	}

	if _, err := conn.Write(version[:]); err != nil {
		return err
	}

	if err := verifyWriter(conn); err != nil {
		return err
	}

	_, err := conn.Write([]byte{verified})

	return err
}

// 接続後に別のプロセスがソケットを引き継いでも、最初の接続元として扱わない。
func verifyWriter(conn *net.UnixConn) error {
	reply, err := readReply(conn)
	if err != nil {
		return err
	}
	defer reply.close()

	peer, err := credentials(conn)
	if err != nil {
		return err
	}

	if reply.handle < 0 {
		return os.ErrPermission
	}

	if reply.value != identityVersion || peer.Pid != reply.writer.Pid || peer.Uid != reply.writer.Uid || exited(uintptr(reply.handle)) {
		return os.ErrPermission
	}

	return nil
}
