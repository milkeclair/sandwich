package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

// Reveal は現在の発信について、仲介通信から受け取った相手の署名を一度だけ照合する。
func (d *Devices) Reveal(ctx context.Context, local string, owner signaling.Owner, proof authentication.Proof, resume bool) (authentication.Proof, signaling.Decision, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var empty authentication.Proof
	var result signaling.Decision

	check := &d.connection.comparison
	if d.closed || ctx.Err() != nil || !check.viewer || check.invite == nil || check.local != local {
		return empty, result, pairing.ErrKey
	}

	invite := check.invite
	check.invite = nil

	if !owner.Device.Bound() || !receiverNonce.MatchString(owner.Nonce) {
		return empty, result, pairing.ErrKey
	}

	known, err := d.profile.store.Known(ctx, owner.Device)
	if err != nil {
		return empty, result, err
	}

	if resume && !known {
		return empty, result, signaling.ErrRegistration
	}

	reply, code, err := invite.Reveal(d.profile.key, owner.Device, owner.Nonce, proof, known)
	if err != nil {
		return empty, result, err
	}

	if err = ctx.Err(); err != nil {
		return empty, result, err
	}

	check.remote, check.device = owner.Nonce, owner.Device
	check.known, check.receipt = known, reply.Signature
	check.done = ctx.Done()
	result.Known = known
	result.Compare = !known || !proof.Known

	check.mutual = !result.Compare
	if result.Compare {
		result.Code = code
	}

	return reply, result, nil
}
