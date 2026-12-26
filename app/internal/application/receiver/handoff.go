package receiver

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func (config Config) connect(marker string, handoffViewer bool) (*wailsapi.Devices, *signaling.Client) {
	if config.Handoff == nil {
		devices := wailsapi.NewHostDevices(config.Origin, marker)

		if handoffViewer {
			return devices, signaling.WithHandoff(config.Origin, devices)
		}

		return devices, signaling.WithVault(config.Origin, devices)
	}

	devices := wailsapi.NewHandoffHost(config.Origin, marker)

	return devices, signaling.WithHandoff(config.Origin, devices)
}

type handoffBinding struct {
	signals *signaling.Client
	devices *wailsapi.Devices
	session *host.Session
}

func (config Config) bindHandoff(bound handoffBinding) {
	if config.Handoff == nil {
		return
	}

	signals, devices, session := bound.signals, bound.devices, bound.session
	signals.Receiver = devices.Standby
	signals.Inspect = devices.InspectRecovery
	signals.CanShare = nil
	session.Handoff = func(ctx context.Context, local string) error {
		if err := devices.AllowHandoff(ctx, local); err != nil {
			return err
		}

		return config.Handoff(ctx)
	}
}
