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

func bindRDPSession(signals *signaling.Client, devices *wailsapi.Devices) {
	signals.Receiver = devices.Standby
	signals.Inspect = devices.InspectRecovery
	signals.Answer = nil
	signals.CanShare = func() bool { return rdphost.Check() == nil }
	signals.Recovery = &signaling.Recovery{
		Offer: devices.OfferRDP,
		Serve: func(ctx context.Context, link *peer.Link) {
			_ = recovery.ServeRDP(ctx, link, rdphost.DialSession)
		},
	}
}
