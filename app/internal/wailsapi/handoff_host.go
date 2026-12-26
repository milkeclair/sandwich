package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// NewHandoffHost は復旧受付を占有したまま、新しい通常接続だけを準備する。
func NewHandoffHost(origin, marker string) *Devices {
	devices := NewHostDevices(origin, marker)
	devices.ownership.parallel = true
	devices.ownership.handoff = false

	return devices
}

// AllowHandoff は画面を移行する直前に、同じ相手の復旧許可と受信状態を再確認する。
func (d *Devices) AllowHandoff(ctx context.Context, local string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	check := d.connection.comparison
	if !d.ownership.parallel || d.closed || ctx.Err() != nil || check.side.local != local ||
		check.side.viewer || !check.progress.started || !check.consent.allowed || !check.consent.automatic ||
		!check.consent.known || !check.live() || d.ownership.stopped() {
		return pairing.ErrKey
	}

	allowed, err := d.profile.store.Recovery(ctx, d.profile.sealed, check.side.device)
	if err != nil || !allowed {
		return pairing.ErrKey
	}

	return nil
}
