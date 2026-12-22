//go:build linux && !android

package standby

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/wayvnc"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

// Run は同じユーザーが起動したWayVNCの画面がある間だけ復旧要求を受け付ける。
func Run(ctx context.Context, file, origin string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	socket, err := wayvnc.Open()
	if err != nil {
		return err
	}
	defer socket.Close()
	return listen(ctx, file, origin, socket.Check, func(devices *wailsapi.Devices) *signaling.Recovery {
		return &signaling.Recovery{
			Offer: devices.OfferVNC,
			Serve: func(run context.Context, link *peer.Link) {
				recovery.WayVNC(run, link, socket)
			},
		}
	})
}
