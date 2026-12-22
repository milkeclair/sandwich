//go:build linux && !android

package standby

import (
	"context"
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/wayvnc"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

// Run は同じユーザーが起動したWayVNCの画面がある間だけ復旧要求を受け付ける。
func Run(ctx context.Context, file, origin string) error {
	var socket *wayvnc.Socket
	defer func() {
		if socket != nil {
			socket.Close()
		}
	}()
	check := func() error {
		// 最初の画面を確定した後は、同じパスに現れた別の画面へ接続しない。
		if socket != nil {
			return socket.Check()
		}
		var err error
		socket, err = wayvnc.Open()
		if errors.Is(err, os.ErrNotExist) {
			return errors.Join(errSwitching, err)
		}
		return err
	}
	return listen(ctx, listener{file: file, origin: origin, check: check, configure: func(devices *wailsapi.Devices) *signaling.Recovery {
		return &signaling.Recovery{
			Offer: devices.OfferVNC,
			Serve: func(run context.Context, link *peer.Link) {
				recovery.WayVNC(run, link, socket)
			},
		}
	}})
}
