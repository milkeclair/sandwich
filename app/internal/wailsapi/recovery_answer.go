package wailsapi

import (
	"context"
	"crypto/ed25519"
	"slices"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// RecoveryAnswer は受付時に決めた用途と一致する要求だけに応答する。
func (d *Devices) RecoveryAnswer(purpose authentication.Purpose) func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
	return func(ctx context.Context, offer authentication.Description) (*peer.Link, authentication.Description, error) {
		return d.answerRecovery(ctx, offer, purpose)
	}
}

func (d *Devices) answerRecovery(ctx context.Context, offer authentication.Description, purpose authentication.Purpose) (*peer.Link, authentication.Description, error) {
	var empty authentication.Description

	setup, key, err := d.claimOffer(ctx, offer, purpose)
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

func (d *Devices) claimOffer(ctx context.Context, offer authentication.Description, purpose authentication.Purpose) (peer.Recovery, ed25519.PrivateKey, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	var empty peer.Recovery
	if !purpose.IsRecovery() {
		return empty, nil, pairing.ErrKey
	}

	check := d.connection.comparison
	if d.closed || ctx.Err() != nil || check.side.done == nil || check.side.done != ctx.Done() {
		return empty, nil, pairing.ErrKey
	}

	if !check.side.viewer || !check.consent.mutual || !check.consent.allowed || check.proof.verified || !check.consent.known {
		return empty, nil, pairing.ErrKey
	}

	if offer.Type != offerType || offer.Local != check.side.remote || offer.Remote != check.side.local || peer.OfferPurpose(offer.SDP) != purpose {
		return empty, nil, pairing.ErrKey
	}

	if err := d.recheck(ctx); err != nil {
		return empty, nil, err
	}

	setup := peer.Recovery{
		Purpose: purpose, Origin: d.profile.origin,
		Local: check.side.local, Remote: check.side.remote,
		Self: authentication.Identity(d.profile.key), Target: check.side.device, Allowed: d.profile.store.Known,
	}
	// ICE候補の収集中に同じ照合結果から通常共有の署名を発行させない。
	d.connection.comparison = comparison{}

	return setup, slices.Clone(d.profile.key), nil
}

// ResumeDesktop は通常の再試行と同じく、試行ごとにlookupで登録を照合する。
func (d *Devices) ResumeDesktop(ctx context.Context, link *peer.Link, local string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	target, allowed := link.VNCTarget(local)
	if link.Purpose() == authentication.PhysicalSignIn {
		physical, matched := link.ConsoleLoginTarget(local)
		target, allowed = physical.Device, matched && physical.Confirmed
	}

	if !allowed || d.closed || ctx.Err() != nil {
		return false
	}

	d.connection.recovery.Handoff(target, local)

	return true
}

// ExpectDesktop は準備中の操作画面を、照合済みの登録端末の通常共有に限定する。
func (d *Devices) ExpectDesktop(target pairing.Device, nonce string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed || !target.Bound() || !receiverNonce.MatchString(nonce) {
		return false
	}

	d.connection.recovery.Handoff(target, nonce)

	return true
}
