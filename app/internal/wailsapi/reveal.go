package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

// Reveal は現在の発信について、仲介通信から受け取った相手の署名を一度だけ照合する。
func (d *Devices) Reveal(ctx context.Context, request signaling.Verification) (authentication.Proof, signaling.Decision, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var empty authentication.Proof
	var result signaling.Decision

	check := &d.connection.comparison
	if d.closed || ctx.Err() != nil || !check.side.viewer || check.proof.invite == nil || check.side.local != request.Local {
		return empty, result, pairing.ErrKey
	}

	invite := check.proof.invite
	check.proof.invite = nil

	owner, proof := request.Owner, request.Proof
	if !owner.Device.Bound() || !receiverNonce.MatchString(owner.Nonce) {
		return empty, result, pairing.ErrKey
	}

	known, err := d.profile.store.Known(ctx, owner.Device)
	if err != nil {
		return empty, result, err
	}

	if request.Resume && !known {
		return empty, result, signaling.ErrRegistration
	}

	reply, code, err := invite.Reveal(authentication.Disclosure{Viewer: d.profile.key, Host: owner.Device, Remote: owner.Nonce, Proof: proof, Known: known})
	if err != nil {
		return empty, result, err
	}

	if err = ctx.Err(); err != nil {
		return empty, result, err
	}

	check.side.remote, check.side.device = owner.Nonce, owner.Device
	check.consent.known, check.proof.receipt = known, reply.Signature
	check.side.done = ctx.Done()
	result.Known = known
	result.Compare = !known || !proof.Known

	check.consent.mutual = !result.Compare
	if result.Compare {
		result.Code = code
	}

	return reply, result, nil
}
