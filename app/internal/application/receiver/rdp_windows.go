//go:build windows

package receiver

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func bindWindowsRDP(signals *signaling.Client, devices *wailsapi.Devices) {
	signals.AutomaticRDP = &signaling.Recovery{
		Eligible: func(ctx context.Context, local string) bool {
			return devices.AllowsRDP(ctx, local) && rdphost.Check() == nil
		},
		Offer: devices.OfferRDP,
		Serve: func(ctx context.Context, link *peer.Link) {
			_ = recovery.ServeRDP(ctx, link, rdphost.DialSession)
		},
	}
}
