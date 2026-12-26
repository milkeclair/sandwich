//go:build linux && !android

package standby

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/systemd"
	"github.com/milkeclair/sandwich/app/internal/device/wayvnc"
)

const (
	seatPath    = "/run/sandwich-receiver.sock"
	seatTimeout = 10 * time.Second
)

// CheckSeat は端末鍵や通信先を開かずにログイン画面と登録サービスの対応を検査する。
func CheckSeat(ctx context.Context, args []string) error {
	if os.Geteuid() == 0 || os.Getenv("SANDWICH_RESTART") == "1" {
		return os.ErrPermission
	}

	if len(args) == 1 && args[0] == "greeter" {
		return checkService(ctx)
	}

	if len(args) != 2 || args[0] != "receiver" {
		return os.ErrInvalid
	}

	uid, err := strconv.Atoi(args[1])
	if err != nil || uid <= 0 || uid == os.Geteuid() || strconv.Itoa(uid) != args[1] {
		return os.ErrInvalid
	}

	return checkScreen(ctx, uid)
}

func checkService(ctx context.Context) error {
	check, cancel := context.WithTimeout(ctx, seatTimeout)
	defer cancel()
	var dialer net.Dialer

	raw, err := dialer.DialContext(check, "unix", seatPath)
	if err != nil {
		return err
	}

	defer func() { _ = raw.Close() }()

	conn, ok := raw.(*net.UnixConn)
	if !ok {
		return os.ErrInvalid
	}

	if err := wayvnc.VerifyService(check, conn); err != nil {
		return err
	}

	log.Print("ログイン画面と登録サービスを照合しました。")
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	var reply [1]byte
	if _, err := conn.Read(reply[:]); !errors.Is(err, io.EOF) {
		return os.ErrPermission
	}

	return ctx.Err()
}

func checkScreen(parent context.Context, uid int) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()

	conn, err := seatConnection(ctx)
	if err != nil {
		return err
	}

	defer func() { _ = conn.Close() }()

	screen := wayvnc.Greeter{Conn: conn, UID: uid}
	if err := screen.Watch(ctx, stop); err != nil {
		return err
	}

	<-ctx.Done()

	return parent.Err()
}

func seatConnection(parent context.Context) (*net.UnixConn, error) {
	ctx, cancel := context.WithTimeout(parent, seatTimeout)
	defer cancel()

	if os.Getenv("LISTEN_PID") != strconv.Itoa(os.Getpid()) || os.Getenv("LISTEN_FDS") != "1" {
		return nil, os.ErrInvalid
	}

	if err := systemd.VerifySelf(ctx); err != nil {
		return nil, err
	}

	return acceptSeat(ctx)
}

func acceptSeat(ctx context.Context) (*net.UnixConn, error) {
	const firstFD = 3

	file := os.NewFile(firstFD, seatPath)
	if file == nil {
		return nil, os.ErrInvalid
	}

	defer func() { _ = file.Close() }()

	raw, err := net.FileListener(file)
	if err != nil {
		return nil, err
	}

	defer func() { _ = raw.Close() }()

	listener, ok := raw.(*net.UnixListener)
	if !ok || listener.Addr().String() != seatPath {
		return nil, os.ErrPermission
	}

	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()

	return listener.AcceptUnix()
}
