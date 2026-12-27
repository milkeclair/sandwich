package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// RegisterViewer は操作経路が確立してから、許可した接続の相手を記録する。
func (d *Devices) RegisterViewer(ctx context.Context, local string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	check := &d.connection.comparison
	if d.closed || check.side.viewer || !check.progress.started || !check.proof.verified || local == "" || check.side.local != local {
		return pairing.ErrKey
	}

	select {
	case <-check.side.done:
		return pairing.ErrKey
	default:
	}

	save, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	if err := d.record(save); err != nil {
		return err
	}

	check.progress.pendingDisplay = true

	return nil
}

// Displayed は操作側で最初の映像を表示できたときに、ホストの再試行回数を戻す。
func (d *Devices) Displayed(local string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	check := &d.connection.comparison
	if !check.progress.pendingDisplay || local != check.side.local {
		return
	}

	check.progress.pendingDisplay = false
	d.connection.recovery.Reset(check.side.device, check.side.local)
}

func (d *Devices) record(ctx context.Context) error {
	check := &d.connection.comparison
	// 共有の準備中に解除された相手を新規登録として復活させない。
	if check.consent.known {
		if err := d.recheck(ctx); err != nil {
			*check = comparison{}

			return err
		}
	} else {
		if err := d.profile.store.Register(ctx, check.side.device); err != nil {
			return err
		}

		check.consent.known = true
	}

	if name := check.side.name; name != nil {
		// 相手が申告した表示名は認証や自動許可の条件に含めない。
		_ = d.profile.store.SavePeerName(ctx, pairing.Label{Device: check.side.device, Name: *name})
	}

	// 操作側からの登録要求は、最初の映像を描画した後に届く。
	if check.side.viewer {
		d.connection.recovery.Reset(check.side.device, check.side.local)
	}

	return nil
}

func (d *Devices) viewerSettings(ctx context.Context, call operation) error {
	req, reply := call.req, call.reply

	if !d.connection.comparison.side.viewer || !d.connection.comparison.matches(req) || !d.connection.comparison.proof.verified {
		return pairing.ErrKey
	}

	if req.Action == "video" {
		return d.profile.store.SaveVideo(ctx, req.Device, req.Video)
	}

	if err := d.record(ctx); err != nil {
		return err
	}

	settings, err := d.profile.store.Video(ctx, req.Device)
	reply.Video = &settings

	return err
}

// Viewing は通常の接続で最初の画面が届いて登録が確定した相手だけを対象にする。
func (d *Devices) Viewing(local string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	c := &d.connection.comparison

	return !d.closed && local != "" && c.side.local == local && c.side.viewer && c.consent.known && c.proof.verified && c.live()
}
