package receiver

import (
	"context"
	"path/filepath"

	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

type ViewerConfig struct {
	File, Origin string
	Source       authentication.Purpose
}

// ConfigureHandoffViewer は操作側に引き継ぎ専用の発信を用意する。
func (h *Host) ConfigureHandoffViewer(config ViewerConfig) {
	h.Close()
	h.marker = filepath.Join(filepath.Dir(config.File), "receiving-stopped")
	devices := wailsapi.NewHostDevices(config.Origin, h.marker)

	connect := signaling.WithVault
	if config.Source == authentication.RDP {
		connect = signaling.WithHandoff
	}

	signals := connect(config.Origin, devices)
	bindDevices(signals, devices)
	signals.SetPaused(h.Stopped())
	h.Devices, h.Signals, h.Session = devices, signals, &host.Session{}
}

func (config Config) connect(marker string) (*wailsapi.Devices, *signaling.Client) {
	if config.Handoff == nil {
		devices := wailsapi.NewHostDevices(config.Origin, marker)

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
