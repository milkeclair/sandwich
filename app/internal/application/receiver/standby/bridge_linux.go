//go:build linux && !android

package standby

import (
	"context"
	"net"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/wayvnc"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

// RunSeat は登録を扱う systemd サービスと greetd の画面を別のプロセスで実行する。
func RunSeat(ctx context.Context, args []string) error {
	if os.Geteuid() == 0 || os.Getenv("SANDWICH_RESTART") == "1" {
		return os.ErrPermission
	}

	switch {
	case len(args) == 2 && args[0] == "receiver":
		uid, err := seatUID(args[1])
		if err != nil {
			return err
		}

		return receiveSeat(ctx, uid)
	case len(args) == 1 && args[0] == "greeter":
		return serveSeat(ctx)
	case len(args) == 1 && (args[0] == "credential" || args[0] == "credential-name"):
		return prepareCredential(ctx, args[0] == "credential")
	default:
		return os.ErrInvalid
	}
}

func receiveSeat(parent context.Context, uid int) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()

	socket, err := seatListener(ctx)
	if err != nil {
		return err
	}

	defer func() { _ = socket.Close() }()

	control, err := acceptSeat(ctx, socket)
	if err != nil {
		return err
	}

	defer func() { _ = control.Close() }()

	return listenSeat(ctx, seatReceiver{stop: stop, uid: uid, socket: socket, control: control})
}

type seatReceiver struct {
	stop    context.CancelFunc
	uid     int
	socket  *net.UnixListener
	control *net.UnixConn
}

func listenSeat(ctx context.Context, seat seatReceiver) error {
	stop, uid, socket, control := seat.stop, seat.uid, seat.socket, seat.control

	endpoint, err := seatEndpoint()
	if err != nil {
		return err
	}

	access, err := wailsapi.OpenEligibility(ctx, endpoint.origin)
	if err != nil {
		return err
	}

	defer func() { _ = access.Close() }()

	greeter := wayvnc.Greeter{Conn: control, UID: uid, Allowed: allowSeat(endpoint, access.Check)}
	screen := recovery.Screen{Dial: func(run context.Context) (net.Conn, error) {
		return greeter.RequestStream(run, func(request context.Context) (*net.UnixConn, error) {
			return acceptSeat(request, socket)
		})
	}}

	if err := greeter.Watch(ctx, func() {
		screen.Retire()
		stop()
	}); err != nil {
		return err
	}

	endpoint.check = ctx.Err

	return listen(ctx, listener{endpointGuard: endpoint, configure: func(_ context.Context, devices *wailsapi.Devices) (*signaling.Recovery, error) {
		return &signaling.Recovery{Offer: devices.OfferVNC, Serve: screen.Serve}, nil
	}})
}

func serveSeat(parent context.Context) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()

	socket, err := wayvnc.Open()
	if err != nil {
		return err
	}
	defer socket.Close()

	if err := socket.Watch(ctx, stop); err != nil {
		return err
	}

	go func() {
		defer stop()
		_ = monitor(ctx, socket.Check)
	}()

	return relaySeat(ctx, socket)
}

func relaySeat(ctx context.Context, socket *wayvnc.Socket) error {
	control, err := openSeat(ctx)
	if err != nil {
		return err
	}

	defer func() { _ = control.Close() }()

	check, cancel := context.WithTimeout(ctx, seatTimeout)
	defer cancel()

	if err := wayvnc.VerifyService(check, control); err != nil {
		return err
	}

	return socket.RelayGreeter(ctx, control, openSeat)
}

func openSeat(ctx context.Context) (*net.UnixConn, error) {
	check, cancel := context.WithTimeout(ctx, seatTimeout)
	defer cancel()
	var dialer net.Dialer

	raw, err := dialer.DialContext(check, "unix", seatPath)
	if err != nil {
		return nil, err
	}

	conn, ok := raw.(*net.UnixConn)
	if !ok {
		_ = raw.Close()

		return nil, os.ErrInvalid
	}

	return conn, nil
}
