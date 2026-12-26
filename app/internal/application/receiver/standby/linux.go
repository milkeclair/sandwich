//go:build linux && !android

package standby

import (
	"context"
	"errors"
	"os"

	"golang.org/x/sys/unix"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/wayvnc"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func prepareListener(stop context.CancelFunc) (listener, func(), error) {
	var screen recovery.Screen
	var socket *wayvnc.Socket
	closeSocket := func() {
		if socket != nil {
			socket.Close()
		}
	}

	check := func() error {
		// 最初の画面を確定した後は、同じパスに現れた別の画面へ接続しない。
		if socket != nil {
			err := socket.Check()
			// 定期確認が画面交代の通知より先に終了を検出することもある。
			if err != nil {
				screen.Retire()
			}

			return err
		}

		var err error

		socket, err = wayvnc.Open()
		// 再起動時は前のソケットが残ったまま次の待受を準備する場合がある。
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, unix.ECONNREFUSED) {
			return errors.Join(errSwitching, err)
		}

		return err
	}

	return listener{check: check, configure: func(ctx context.Context, devices *wailsapi.Devices) (*signaling.Recovery, error) {
		screen.Dial = socket.DialGreeter

		if err := socket.Watch(ctx, func() {
			screen.Retire()
			stop()
		}); err != nil {
			return nil, err
		}

		return &signaling.Recovery{
			Offer: devices.OfferVNC,
			Serve: screen.Serve,
		}, nil
	}}, closeSocket, nil
}
