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

	check := &d.connection.comparison
	if d.closed || ctx.Err() != nil || !check.side.viewer || check.proof.invite == nil || check.side.local != request.Local {
		return empty, signaling.Decision{}, pairing.ErrKey
	}

	invite := check.proof.invite
	check.proof.invite = nil

	owner, proof := request.Owner, request.Proof

	result, err := d.knownOwner(ctx, request)
	if err != nil {
		return empty, signaling.Decision{}, err
	}

	reply, code, err := invite.Reveal(authentication.Disclosure{Viewer: d.profile.key, Host: owner.Device, Remote: owner.Nonce, Proof: proof, Known: result.Known})
	if err != nil {
		return empty, signaling.Decision{}, err
	}

	if err = ctx.Err(); err != nil {
		return empty, signaling.Decision{}, err
	}

	check.disclosed(ctx, disclosure{owner: owner, mutual: proof.Known, reply: reply, code: code}, &result)

	return reply, result, nil
}

type disclosure struct {
	owner  signaling.Owner
	mutual bool
	reply  authentication.Proof
	code   string
}

func (check *comparison) disclosed(ctx context.Context, verified disclosure, result *signaling.Decision) {
	owner, known, reply := verified.owner, result.Known, verified.reply
	check.side.remote, check.side.device = owner.Nonce, owner.Device
	check.consent.known, check.proof.receipt = known, reply.Signature
	check.side.done = ctx.Done()
	result.Compare = !known || !verified.mutual

	check.consent.mutual = !result.Compare
	if result.Compare {
		result.Code = verified.code
	}
}

func (d *Devices) knownOwner(ctx context.Context, request signaling.Verification) (signaling.Decision, error) {
	owner := request.Owner
	if !owner.Device.Bound() || !receiverNonce.MatchString(owner.Nonce) {
		return signaling.Decision{}, pairing.ErrKey
	}

	target, handoff := d.connection.recovery.DesktopTarget()
	if handoff && (!request.Resume || target != owner.Device || !request.Proof.Known) {
		return signaling.Decision{}, signaling.ErrRegistration
	}

	known, err := d.profile.store.Known(ctx, owner.Device)
	if err != nil {
		return signaling.Decision{}, err
	}

	if request.Resume && !known {
		return signaling.Decision{}, signaling.ErrRegistration
	}

	return signaling.Decision{Known: known, DesktopOnly: handoff}, nil
}
