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

	if err := d.record(save); err != nil {
		return err
	}

	check.pendingDisplay = true

	return nil
}

// Displayed は操作側で最初の映像を表示できたときに、ホストの再試行回数を戻す。
func (d *Devices) Displayed(local string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	check := &d.comparison
	if !check.pendingDisplay || local != check.local {
		return
	}

	check.pendingDisplay = false
	d.recovery.Reset(check.device, check.local)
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

	// 操作側からの登録要求は、最初の映像を描画した後に届く。
	if check.viewer {
		d.recovery.Reset(check.device, check.local)
	}

	return nil
}

func (d *Devices) viewerSettings(ctx context.Context, req request, reply *result) error {
	if !d.comparison.viewer || !d.comparison.matches(req) || !d.comparison.verified {
		return pairing.ErrKey
	}

	if req.Action == "video" {
		return d.store.SaveVideo(ctx, req.Device, req.Video)
	}

	if err := d.record(ctx); err != nil {
		return err
	}

	settings, err := d.store.Video(ctx, req.Device)
	reply.Video = &settings

	return err
}
