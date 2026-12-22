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
	var empty authentication.Description
	setup, key, err := d.claimIncoming(ctx, local)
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

func (d *Devices) claimIncoming(ctx context.Context, local string) (peer.Recovery, ed25519.PrivateKey, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var empty peer.Recovery
	check := d.comparison
	if d.closed || ctx.Err() != nil || check.done == nil || check.done != ctx.Done() || check.local != local {
		return empty, nil, pairing.ErrKey
	}
	if check.viewer || check.started || !check.checked || !check.allowed || !check.known || !check.automatic {
		return empty, nil, pairing.ErrKey
	}
	// 通信候補の収集中に、同じ許可で通常共有を並行して開始させない。
	d.comparison = comparison{}
	store, sealed := d.store, slices.Clone(d.sealed)
	setup := peer.Recovery{
		Purpose: authentication.RDP, Origin: d.origin, Local: check.local, Remote: check.remote,
		Self: authentication.Identity(d.key), Target: check.device,
		Allowed: func(ctx context.Context, target pairing.Device) (bool, error) {
			return store.Recovery(ctx, sealed, target)
		},
	}
	return setup, slices.Clone(d.key), nil
}
