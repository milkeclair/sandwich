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

	return d.approval(ctx, req, outcome)
}

func (d *Devices) approval(ctx context.Context, req request, reply *result) error {
	check := &d.connection.comparison

	exchange := req.Exchange
	if !check.matches(req) {
		return pairing.ErrKey
	}

	switch req.Action {
	case actionCompare:
		return d.confirm(ctx, req, reply)
	case "matched":
		if !check.side.viewer || check.proof.receipt == "" || check.consent.allowed {
			return pairing.ErrKey
		}

		if err := d.recheck(ctx); err != nil {
			*check = comparison{}

			return err
		}

		reply.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(d.profile.key, check.confirmation()))
		check.consent.allowed = true
	case actionChecked:
		if err := check.verify(exchange.Proof.Signature); err != nil {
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

	if !check.ready() {
		return nil
	}

	if err := d.recheck(ctx); err != nil {
		*check = comparison{}

		return err
	}

	if ctx.Err() != nil || !check.live() {
		*check = comparison{}

		return pairing.ErrKey
	}

	check.consent.allowed = true
	reply.Ready = true

	return nil
}

func (d *Devices) recheck(ctx context.Context) error {
	check := &d.connection.comparison
	if !check.consent.known {
		return nil
	}

	confirm := d.profile.store.Known
	if check.consent.automatic {
		confirm = d.profile.store.Automatic
	}

	valid, err := confirm(ctx, check.side.device)
	if err != nil {
		return err
	}

	if !valid {
		return pairing.ErrKey
	}

	return nil
}

func (d *Devices) confirm(ctx context.Context, req request, outcome *result) error {
	check := &d.connection.comparison
	exchange := req.Exchange
	var err error

	if check.proof.reply == nil {
		return pairing.ErrKey
	}

	outcome.Code, err = check.proof.reply.Confirm(exchange.Proof)
	check.proof.reply = nil

	if err != nil {
		return err
	}

	outcome.Known, err = d.profile.store.Known(ctx, req.Device)
	if err != nil {
		return err
	}

	outcome.Compare = !outcome.Known || !exchange.Proof.Known
	if !outcome.Compare {
		outcome.Automatic, err = d.profile.store.Automatic(ctx, req.Device)
		if err != nil {
			return err
		}
	}

	check.proof.receipt = exchange.Proof.Signature
	check.consent.known, check.consent.automatic = outcome.Known, outcome.Automatic

	return nil
}
