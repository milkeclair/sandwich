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
	var res result

	var decision signaling.Decision
	if ctx.Err() != nil || d.closed || d.store.DB == nil || !receiverNonce.MatchString(local) {
		return res.Proof, decision, pairing.ErrKey
	}

	req := request{Device: d.comparison.device, Exchange: exchange{Local: local, Proof: msg.Proof}}
	switch msg.Type {
	case "request":
		req.Action = "accept"
		req.Device = msg.Device
		req.Exchange.Remote = msg.Nonce
		req.Exchange.Commitment = msg.Commitment
	case "viewerKey":
		req.Action = "compare"
	case "answer":
		check := &d.comparison
		if check.done != ctx.Done() || check.viewer || !check.started || check.verified || !check.matches(req) {
			return res.Proof, decision, pairing.ErrKey
		}

		desc := authentication.Description{
			Type: msg.Type, Local: local, Remote: check.remote, SDP: msg.SDP, Signature: msg.Signature,
		}
		if err := desc.Verify(authentication.Desktop, d.origin, authentication.Identity(d.key), check.device); err != nil {
			return res.Proof, decision, err
		}

		check.verified = true

		return res.Proof, decision, nil
	case "checked":
		req.Action = "checked"
	default:
		return res.Proof, decision, pairing.ErrKey
	}

	if req.Action != "accept" && d.comparison.done != ctx.Done() {
		return res.Proof, decision, pairing.ErrKey
	}

	if err := d.compare(ctx, req, &res); err != nil {
		return res.Proof, decision, err
	}

	if req.Action == "accept" {
		d.comparison.done = ctx.Done()
		context.AfterFunc(ctx, func() {
			d.mu.Lock()
			defer d.mu.Unlock()

			if d.comparison.done == ctx.Done() && !d.comparison.started {
				d.comparison = comparison{}
			}
		})
	}

	decision = signaling.Decision{Known: res.Known, Automatic: res.Automatic, Compare: res.Compare, Code: res.Code, Ready: res.Ready}

	return res.Proof, decision, nil
}

func (check *comparison) live() bool {
	if check.started {
		return true
	}

	select {
	case <-check.done:
		return false
	default:
		return true
	}
}
