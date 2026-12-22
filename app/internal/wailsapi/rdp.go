package wailsapi

import (
	"context"
	"crypto/ed25519"
	"slices"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// AnswerRDP は仲介通信から受け取った復旧用の要求だけに応答する。
func (d *Devices) AnswerRDP(ctx context.Context, offer authentication.Description) (*peer.Link, authentication.Description, error) {
	var empty authentication.Description
	setup, key, err := d.claimRDP(ctx, offer)
	if err != nil {
		return nil, empty, err
	}
	defer clear(key)
	link, err := peer.NewLink(ctx, setup)
	if err != nil {
		return nil, empty, err
	}
	answer, err := link.Answer(ctx, key, offer)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		link.Close()
		return nil, empty, err
	}
	return link, answer, nil
}

func (d *Devices) claimRDP(ctx context.Context, offer authentication.Description) (peer.Recovery, ed25519.PrivateKey, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var empty peer.Recovery
	check := d.comparison
	if d.closed || ctx.Err() != nil || check.done != ctx.Done() {
		return empty, nil, pairing.ErrKey
	}
	if !check.viewer || !check.mutual || !check.allowed || check.verified || !check.known {
		return empty, nil, pairing.ErrKey
	}
	if offer.Type != "offer" || offer.Local != check.remote || offer.Remote != check.local || !peer.RDPOffer(offer.SDP) {
		return empty, nil, pairing.ErrKey
	}
	if err := d.recheck(ctx); err != nil {
		return empty, nil, err
	}
	setup := peer.Recovery{
		Purpose: authentication.RDP, Origin: d.origin,
		Local: check.local, Remote: check.remote,
		Self: authentication.Identity(d.key), Target: check.device, Allowed: d.store.Known,
	}
	// ICE候補の収集中に同じ照合結果から通常共有の署名を発行させない。
	d.comparison = comparison{}
	return setup, slices.Clone(d.key), nil
}
