package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type comparison struct {
	side     participant
	proof    verification
	consent  permission
	progress sharing
}

type participant struct {
	done          <-chan struct{}
	local, remote string
	device        pairing.Device
	name          *string
	viewer        bool
}

type verification struct {
	invite            *authentication.Invitation
	reply             *authentication.Reply
	receipt           string
	checked, verified bool
}

type permission struct {
	known, automatic, mutual bool
	manual, allowed          bool
}

type sharing struct {
	started, pendingDisplay bool
}

type exchange struct {
	Reason     string               `json:"reason"`
	Local      string               `json:"local"`
	Remote     string               `json:"remote"`
	Commitment string               `json:"commitment"`
	Proof      authentication.Proof `json:"proof"`
}

func (check *comparison) matches(req request) bool {
	return check.live() && check.side.local != "" && check.side.local == req.Exchange.Local && check.side.device == req.Device
}

func (check *comparison) permits(req request) bool {
	desc := req.Description

	return check.live() && check.consent.allowed && check.side.device == req.Device && desc.Local == check.side.local && desc.Remote == check.side.remote
}

func (d *Devices) compare(ctx context.Context, req request, outcome *result) error {
	check := &d.connection.comparison
	exchange := req.Exchange
	var err error

	switch req.Action {
	case "discard":
		if check.side.local == exchange.Local {
			*check = comparison{}
		}

		return nil
	case "invite":
		*check = comparison{side: participant{local: exchange.Local, viewer: true}}
		check.proof.invite, outcome.Commitment, err = authentication.Invite(authentication.Offer{Origin: d.profile.origin, Viewer: outcome.Self, Target: req.Challenge, Nonce: exchange.Local})

		return err
	case actionAccept:
		return d.accept(ctx, operation{req: req, reply: outcome})
	}

	return d.approval(ctx, req, outcome)
}

func (d *Devices) approval(ctx context.Context, req request, reply *result) error {
	check := &d.connection.comparison

	if !check.matches(req) {
		return pairing.ErrKey
	}

	switch req.Action {
	case actionCompare:
		return d.confirm(ctx, operation{req: req, reply: reply})
	case "matched":
		var err error
		reply.Signature, err = d.matchViewer(ctx)

		return err
	default:
		return d.hostApproval(ctx, operation{req: req, reply: reply})
	}
}

func (d *Devices) hostApproval(ctx context.Context, call operation) error {
	check := &d.connection.comparison

	req, reply := call.req, call.reply
	switch req.Action {
	case actionChecked:
		if err := check.verify(req.Exchange.Proof.Signature); err != nil {
			return err
		}
	case actionConsent:
		if check.side.viewer || check.proof.receipt == "" || check.consent.manual || check.consent.automatic || check.consent.allowed {
			return pairing.ErrKey
		}

		check.consent.manual = true
	default:
		return pairing.ErrKey
	}

	var err error
	reply.Ready, err = d.allowHost(ctx)

	return err
}

func (d *Devices) allowHost(ctx context.Context) (bool, error) {
	check := &d.connection.comparison
	if !check.ready() {
		return false, nil
	}

	if err := d.recheck(ctx); err != nil {
		*check = comparison{}

		return false, err
	}

	if ctx.Err() != nil || !check.live() {
		*check = comparison{}

		return false, pairing.ErrKey
	}

	check.consent.allowed = true

	return true, nil
}

func (d *Devices) accept(ctx context.Context, call operation) error {
	req, outcome := call.req, call.reply
	check := &d.connection.comparison
	exchange := req.Exchange
	var err error

	if !req.Device.Bound() {
		return pairing.ErrKey
	}

	outcome.Known, err = d.profile.store.Known(ctx, req.Device)
	if err != nil {
		return err
	}

	*check = comparison{side: participant{local: exchange.Local, remote: exchange.Remote, device: req.Device}}
	check.proof.reply, outcome.Proof, err = authentication.Accept(authentication.Acceptance{Origin: d.profile.origin, Host: d.profile.key, Viewer: req.Device, Local: exchange.Local, Remote: exchange.Remote, Commit: exchange.Commitment, Known: outcome.Known})

	return err
}

func (d *Devices) matchViewer(ctx context.Context) (string, error) {
	check := &d.connection.comparison

	if !check.side.viewer || check.proof.receipt == "" || check.consent.allowed {
		return "", pairing.ErrKey
	}

	if err := d.recheck(ctx); err != nil {
		*check = comparison{}

		return "", err
	}

	signature := base64.RawURLEncoding.EncodeToString(ed25519.Sign(d.profile.key, check.confirmation()))
	check.consent.allowed = true

	return signature, nil
}
