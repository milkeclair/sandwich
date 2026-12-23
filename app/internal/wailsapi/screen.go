package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/portal"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func (d *Devices) hosting(local string) bool {
	check := &d.connection.comparison

	return !d.closed && !check.side.viewer && check.consent.allowed && check.progress.started && local != "" && local == check.side.local
}

func (d *Devices) screen() keystore.Screen {
	device := d.connection.comparison.side.device

	return keystore.Screen{Key: d.profile.key, Scope: d.profile.origin + "\x00" + device.Key + "\x00" + device.Binding}
}

// Restore は自動許可された共有の開始時だけOSの復元情報を渡す。
func (d *Devices) Restore(ctx context.Context, local string) (portal.Selection, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.hosting(local) {
		return portal.Selection{}, pairing.ErrKey
	}

	if !d.connection.comparison.consent.automatic {
		return portal.Selection{}, nil
	}

	device := d.connection.comparison.side.device

	ticket, err := d.profile.store.TakeScreen(ctx, device)
	if err != nil {
		return portal.Selection{}, err
	}

	var selection portal.Selection
	if len(ticket) > 0 {
		selection.Token, err = d.screen().Open(ticket)
		if err != nil {
			return portal.Selection{}, err
		}
	}

	selection.Save = d.screenSaver(local, device)

	return selection, nil
}

func (d *Devices) screenSaver(local string, device pairing.Device) func(context.Context, string) error {
	return func(ctx context.Context, token string) error {
		d.mu.Lock()
		defer d.mu.Unlock()

		if !d.hosting(local) || !d.connection.comparison.consent.automatic || device != d.connection.comparison.side.device {
			return pairing.ErrKey
		}

		sealed, err := d.screen().Seal(token)
		if err != nil {
			return err
		}

		return d.profile.store.SaveScreen(ctx, device, sealed)
	}
}
