package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// KnownAdministrativePeer はホストで選んだ登録端末の鍵と登録の組を照合する。
func (d *Devices) KnownAdministrativePeer(ctx context.Context, device pairing.Device) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed || d.profile.store.DB == nil || !device.Bound() {
		return false
	}

	check, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	known, err := d.profile.store.Known(check, device)

	return err == nil && known
}

// AdministrativeViewer は実際に開始した共有の、照合済み登録端末を返す。
func (d *Devices) AdministrativeViewer(ctx context.Context, local string) (pairing.Device, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	current := &d.connection.comparison
	if !d.hosting(local) || !current.proof.checked || !current.consent.known || !current.side.device.Bound() {
		return pairing.Device{}, false
	}

	check, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	if d.recheck(check) != nil || !current.live() {
		return pairing.Device{}, false
	}

	return current.side.device, true
}

// SetupAdministrative stores an explicit approval for the exact registered device.
func (d *Devices) SetupAdministrative(ctx context.Context, grant pairing.AdministrativeGrant) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed || d.profile.store.DB == nil {
		return false
	}

	check, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	return d.profile.store.SetAdministrative(check, grant) == nil
}

func (d *Devices) AdministrativeAllowed(ctx context.Context, device pairing.Device) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed || d.profile.store.DB == nil {
		return false
	}

	check, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	return d.profile.store.Administrative(check, device)
}
