//go:build windows

package standby

import (
	"context"
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func prepareListener(_ context.CancelFunc) (listener, func(), error) {
	if !batch() {
		return listener{}, nil, os.ErrPermission
	}

	return listener{check: available, configure: func(_ context.Context, devices *wailsapi.Devices) (*signaling.Recovery, error) {
		return &signaling.Recovery{Offer: devices.OfferRDP, Serve: func(ctx context.Context, link *peer.Link) {
			_ = recovery.ServeRDP(ctx, link, rdphost.Dial)
		}}, nil
	}}, nil, nil
}

func available() error {
	if err := rdphost.Check(); err != nil {
		return err
	}

	err := rdphost.Console()
	if errors.Is(err, rdphost.ErrUnavailable) {
		return errSwitching
	}

	return err
}
