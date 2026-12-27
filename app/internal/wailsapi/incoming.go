package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

// Inspect は同じ通信の着信・開示・確認だけを一つの照合として扱う。
func (d *Devices) Inspect(ctx context.Context, local string, msg signaling.Incoming) (authentication.Proof, signaling.Decision, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.inspect(ctx, local, msg)
}

func (d *Devices) inspect(ctx context.Context, local string, msg signaling.Incoming) (authentication.Proof, signaling.Decision, error) {
	var reply result

	var decision signaling.Decision
	if ctx.Err() != nil || d.closed || d.profile.store.DB == nil || !receiverNonce.MatchString(local) {
		return reply.Proof, decision, pairing.ErrKey
	}

	req := request{Device: d.connection.comparison.side.device, Exchange: exchange{Local: local, Proof: msg.Proof}}
	switch msg.Type {
	case "request":
		req.Action, req.Nickname = actionAccept, msg.Name
		req.Device = msg.Device
		req.Exchange.Remote = msg.Nonce
		req.Exchange.Commitment = msg.Commitment
	case "viewerKey":
		req.Action = actionCompare
	case "answer":
		return reply.Proof, decision, d.verifyAnswer(ctx, req, msg)
	case actionChecked:
		req.Action = actionChecked
	default:
		return reply.Proof, decision, pairing.ErrKey
	}

	return d.decide(ctx, req)
}

func (d *Devices) decide(ctx context.Context, req request) (authentication.Proof, signaling.Decision, error) {
	var reply result
	var decision signaling.Decision

	if req.Action != actionAccept && d.connection.comparison.side.done != ctx.Done() {
		return reply.Proof, decision, pairing.ErrKey
	}

	if err := d.compare(ctx, req, &reply); err != nil {
		return reply.Proof, decision, err
	}

	if req.Action == actionAccept {
		d.connection.comparison.side.name = req.Nickname
		d.trackInvite(ctx)
	}

	decision = signaling.Decision{Known: reply.Known, Automatic: reply.Automatic, Compare: reply.Compare, Code: reply.Code, Ready: reply.Ready}

	return reply.Proof, decision, nil
}

func (check *comparison) live() bool {
	if check.progress.started {
		return true
	}

	select {
	case <-check.side.done:
		return false
	default:
		return true
	}
}

func (d *Devices) verifyAnswer(ctx context.Context, req request, msg signaling.Incoming) error {
	check := &d.connection.comparison
	if check.side.done != ctx.Done() || check.side.viewer || !check.progress.started || check.proof.verified || !check.matches(req) {
		return pairing.ErrKey
	}

	desc := authentication.Description{
		Type: msg.Type, Local: req.Exchange.Local, Remote: check.side.remote, SDP: msg.SDP, Signature: msg.Signature,
	}
	if err := desc.Verify(authentication.Recipient{Purpose: authentication.Desktop, Origin: d.profile.origin, Self: authentication.Identity(d.profile.key), Peer: check.side.device}); err != nil {
		return err
	}

	check.proof.verified = true

	return nil
}

func (d *Devices) trackInvite(ctx context.Context) {
	d.connection.comparison.side.done = ctx.Done()
	context.AfterFunc(ctx, func() {
		d.mu.Lock()
		defer d.mu.Unlock()

		if d.connection.comparison.side.done == ctx.Done() && !d.connection.comparison.progress.started {
			d.connection.comparison = comparison{}
		}
	})
}
