package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type comparison struct {
	done                       <-chan struct{}
	local, remote              string
	device                     pairing.Device
	invite                     *authentication.Invitation
	reply                      *authentication.Reply
	viewer                     bool
	known, automatic, mutual   bool
	manual, started            bool
	pendingDisplay             bool
	receipt                    string
	checked, allowed, verified bool
}

type exchange struct {
	Reason     string               `json:"reason"`
	Local      string               `json:"local"`
	Remote     string               `json:"remote"`
	Commitment string               `json:"commitment"`
	Proof      authentication.Proof `json:"proof"`
}

func (check *comparison) matches(req request) bool {
	return check.live() && check.local != "" && check.local == req.Exchange.Local && check.device == req.Device
}

func (check *comparison) permits(req request) bool {
	desc := req.Description

	return check.live() && check.allowed && check.device == req.Device && desc.Local == check.local && desc.Remote == check.remote
}

func (d *Devices) compare(ctx context.Context, req request, outcome *result) error {
	check := &d.connection.comparison
	exchange := req.Exchange
	var err error

	switch req.Action {
	case "discard":
		if check.local == exchange.Local {
			*check = comparison{}
		}

		return nil
	case "invite":
		*check = comparison{local: exchange.Local, viewer: true}
		check.invite, outcome.Commitment, err = authentication.Invite(d.profile.origin, outcome.Self, req.Challenge, exchange.Local)

		return err
	case actionAccept:
		if !req.Device.Bound() {
			return pairing.ErrKey
		}

		outcome.Known, err = d.profile.store.Known(ctx, req.Device)
		if err != nil {
			return err
		}

		*check = comparison{local: exchange.Local, remote: exchange.Remote, device: req.Device}
		check.reply, outcome.Proof, err = authentication.Accept(d.profile.origin, d.profile.key, req.Device, exchange.Local, exchange.Remote, exchange.Commitment, outcome.Known)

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
		if !check.viewer || check.receipt == "" || check.allowed {
			return pairing.ErrKey
		}

		if err := d.recheck(ctx); err != nil {
			*check = comparison{}

			return err
		}

		reply.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(d.profile.key, check.confirmation()))
		check.allowed = true
	case actionChecked:
		if err := check.verify(exchange.Proof.Signature); err != nil {
			return err
		}
	case actionConsent:
		if check.viewer || check.receipt == "" || check.manual || check.automatic || check.allowed {
			return pairing.ErrKey
		}

		check.manual = true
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

	check.allowed = true
	reply.Ready = true

	return nil
}

// 操作側の開示署名は双方の一時鍵、端末鍵、乱数、仲介先に結び付いている。
func (check *comparison) confirmation() []byte {
	return []byte("sandwich/checked/v1/" + check.receipt)
}

func (check *comparison) verify(signature string) error {
	if check.viewer || check.receipt == "" || check.checked {
		return pairing.ErrKey
	}

	pub, err := check.device.PublicKey()
	if err != nil {
		return err
	}

	sig, err := base64.RawURLEncoding.Strict().DecodeString(signature)
	if err != nil || !ed25519.Verify(pub, check.confirmation(), sig) {
		return pairing.ErrKey
	}

	check.checked = true

	return nil
}

func (d *Devices) recheck(ctx context.Context) error {
	check := &d.connection.comparison
	if !check.known {
		return nil
	}

	confirm := d.profile.store.Known
	if check.automatic {
		confirm = d.profile.store.Automatic
	}

	valid, err := confirm(ctx, check.device)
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

	if check.reply == nil {
		return pairing.ErrKey
	}

	outcome.Code, err = check.reply.Confirm(exchange.Proof)
	check.reply = nil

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

	check.receipt = exchange.Proof.Signature
	check.known, check.automatic = outcome.Known, outcome.Automatic

	return nil
}
