package wailsapi

import (
	"context"
	"crypto/ed25519"
	"slices"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// OfferRDP は通常共有の代わりに今回の着信を復旧接続に使用する。
func (d *Devices) OfferRDP(ctx context.Context, local string) (*peer.Link, authentication.Description, error) {
	return d.offerRecovery(ctx, local, authentication.RDP)
}

// OfferVNC は登録済みの自動許可端末向けにVNCの復旧要求を発行する。
func (d *Devices) OfferVNC(ctx context.Context, local string) (*peer.Link, authentication.Description, error) {
	return d.offerRecovery(ctx, local, authentication.VNC)
}

func (d *Devices) offerRecovery(ctx context.Context, local string, purpose authentication.Purpose) (*peer.Link, authentication.Description, error) {
	var empty authentication.Description

	setup, key, err := d.claimIncoming(ctx, local, purpose)
	if err != nil {
		return nil, empty, err
	}
	defer clear(key)

	link, err := peer.NewLink(ctx, setup)
	if err != nil {
		return nil, empty, err
	}

	offer, err := link.Offer(ctx, key)
	if err == nil {
		err = ctx.Err()
	}

	if err != nil {
		link.Close()

		return nil, empty, err
	}

	return link, offer, nil
}

func (d *Devices) claimIncoming(ctx context.Context, local string, purpose authentication.Purpose) (peer.Recovery, ed25519.PrivateKey, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	var empty peer.Recovery
	if purpose != authentication.RDP && purpose != authentication.VNC {
		return empty, nil, pairing.ErrKey
	}

	check := d.connection.comparison
	if d.closed || ctx.Err() != nil || check.side.done == nil || check.side.done != ctx.Done() || check.side.local != local {
		return empty, nil, pairing.ErrKey
	}

	if check.side.viewer || check.progress.started || !check.proof.checked || !check.consent.allowed || !check.consent.known || !check.consent.automatic {
		return empty, nil, pairing.ErrKey
	}

	// 照合後、画面の中継を開始する前にも最新の許可と受信停止を確認する。
	enabled, err := d.profile.store.Recovery(ctx, d.profile.sealed, check.side.device)
	if err != nil || !enabled || d.ownership.stopped() {
		return empty, nil, pairing.ErrKey
	}

	// 通信候補の収集中に、同じ許可で通常共有を並行して開始させない。
	d.connection.comparison = comparison{}
	store, sealed := d.profile.store, slices.Clone(d.profile.sealed)
	access := d.ownership.reception
	setup := peer.Recovery{
		Purpose: purpose, Origin: d.profile.origin, Local: check.side.local, Remote: check.side.remote,
		Self: authentication.Identity(d.profile.key), Target: check.side.device,
		Allowed: func(ctx context.Context, target pairing.Device) (bool, error) {
			enabled, err := store.Recovery(ctx, sealed, target)

			// 別プロセスの受信停止は登録DBを変更しない。
			return enabled && !access.stopped(), err
		},
	}

	return setup, slices.Clone(d.profile.key), nil
}
