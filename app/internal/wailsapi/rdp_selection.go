package wailsapi

import "context"

// AllowsRDP は今回の照合と、現在も残る復旧許可を確かめる。
func (d *Devices) AllowsRDP(ctx context.Context, local string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	check := d.connection.comparison
	if d.closed || ctx.Err() != nil || check.side.done == nil || check.side.done != ctx.Done() ||
		check.side.local != local || check.side.viewer || check.progress.started || !check.proof.checked ||
		!check.consent.allowed || !check.consent.known || !check.consent.automatic || d.ownership.stopped() {
		return false
	}

	enabled, err := d.profile.store.Recovery(ctx, d.profile.sealed, check.side.device)

	return err == nil && enabled
}
