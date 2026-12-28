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
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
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

	uid, err := seatUID(args[1])
	if err != nil {
		return err
	}

	return checkScreen(ctx, uid)
}

func seatUID(text string) (int, error) {
	uid, err := strconv.Atoi(text)
	if err != nil || uid <= 0 || uid == os.Geteuid() || strconv.Itoa(uid) != text {
		return 0, os.ErrInvalid
	}

	return uid, nil
}

func checkService(ctx context.Context) error {
	check, cancel := context.WithTimeout(ctx, seatTimeout)
	defer cancel()

	conn, err := openSeat(check)
	if err != nil {
		return err
	}

	defer func() { _ = conn.Close() }()

	if err := wayvnc.VerifyService(check, conn); err != nil {
		return err
	}

	log.Print("ログイン画面と登録サービスを照合しました。復旧許可を確認しました。")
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

	err = watchGrants(ctx, screen, stop)
	if errors.Is(err, context.Canceled) {
		return parent.Err()
	}

	return err
}

func watchGrants(ctx context.Context, screen wayvnc.Greeter, stop context.CancelFunc) error {
	endpoint, err := seatEndpoint()
	if err != nil {
		return err
	}

	access, err := wailsapi.OpenEligibility(ctx, endpoint.origin)
	if err != nil {
		return err
	}

	defer func() { _ = access.Close() }()
	screen.Allowed = allowSeat(endpoint, access.Check)

	if err := screen.Watch(ctx, stop); err != nil {
		return err
	}

	return monitor(ctx, func() error { return screen.Allowed(ctx) })
}

func allowSeat(endpoint endpointGuard, check func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		target := endpoint
		target.check = func() error { return check(ctx) }

		return guard(target)()
	}
}

func seatConnection(parent context.Context) (*net.UnixConn, error) {
	listener, err := seatListener(parent)
	if err != nil {
		return nil, err
	}

	defer func() { _ = listener.Close() }()

	return acceptSeat(parent, listener)
}

func seatListener(parent context.Context) (*net.UnixListener, error) {
	ctx, cancel := context.WithTimeout(parent, seatTimeout)
	defer cancel()

	if os.Getenv("LISTEN_PID") != strconv.Itoa(os.Getpid()) || os.Getenv("LISTEN_FDS") != "1" {
		return nil, os.ErrInvalid
	}

	if err := systemd.VerifySelf(ctx); err != nil {
		return nil, err
	}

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

	listener, ok := raw.(*net.UnixListener)
	if !ok || listener.Addr().String() != seatPath {
		_ = raw.Close()

		return nil, os.ErrPermission
	}

	return listener, nil
}

func acceptSeat(parent context.Context, listener *net.UnixListener) (*net.UnixConn, error) {
	ctx, cancel := context.WithTimeout(parent, seatTimeout)
	defer cancel()

	deadline, _ := ctx.Deadline()
	if err := listener.SetDeadline(deadline); err != nil {
		return nil, err
	}

	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()

	return listener.AcceptUnix()
}
