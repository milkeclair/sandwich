package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// RegisterViewer は操作経路が確立してから、許可した接続の相手を記録する。
func (d *Devices) RegisterViewer(ctx context.Context, local string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	check := &d.comparison
	if d.closed || check.viewer || !check.started || !check.verified || local == "" || check.local != local {
		return pairing.ErrKey
	}
	select {
	case <-check.done:
		return pairing.ErrKey
	default:
	}
	save, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	return d.record(save)
}

func (d *Devices) record(ctx context.Context) error {
	check := &d.comparison
	// 共有の準備中に解除された相手を新規登録として復活させない。
	if check.known {
		if err := d.recheck(ctx); err != nil {
			*check = comparison{}
			return err
		}
	} else {
		if err := d.store.Register(ctx, check.device); err != nil {
			return err
		}
		check.known = true
	}
	d.recovery.Reset(check.device)
	return nil
}
