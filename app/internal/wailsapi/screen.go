package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/portal"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func (d *Devices) hosting(local string) bool {
	check := &d.connection.comparison

	return !d.closed && !check.viewer && check.allowed && check.started && local != "" && local == check.local
}

func (d *Devices) screen() keystore.Screen {
	device := d.connection.comparison.device

	return keystore.Screen{Key: d.profile.key, Scope: d.profile.origin + "\x00" + device.Key + "\x00" + device.Binding}
}

// Restore は自動許可された共有の開始時だけOSの復元情報を渡す。
func (d *Devices) Restore(ctx context.Context, local string) (portal.Selection, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.hosting(local) {
		return portal.Selection{}, pairing.ErrKey
	}

	if !d.connection.comparison.automatic {
		return portal.Selection{}, nil
	}

	device := d.connection.comparison.device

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

	selection.Save = func(ctx context.Context, token string) error {
		d.mu.Lock()
		defer d.mu.Unlock()

		if !d.hosting(local) || !d.connection.comparison.automatic || device != d.connection.comparison.device {
			return pairing.ErrKey
		}

		sealed, err := d.screen().Seal(token)
		if err != nil {
			return err
		}

		return d.profile.store.SaveScreen(ctx, device, sealed)
	}

	return selection, nil
}
