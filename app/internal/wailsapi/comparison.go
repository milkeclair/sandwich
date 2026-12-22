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
	known, automatic           bool
	manual, started            bool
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

func (d *Devices) compare(ctx context.Context, req request, res *result) error {
	check := &d.comparison
	data := req.Exchange
	var err error
	switch req.Action {
	case "discard":
		if check.local == data.Local {
			*check = comparison{}
		}
		return nil
	case "invite":
		*check = comparison{local: data.Local, viewer: true}
		check.invite, res.Commitment, err = authentication.Invite(d.origin, res.Self, req.Challenge, data.Local)
		return err
	case "accept", "reveal":
		if !req.Device.Bound() {
			return pairing.ErrKey
		}
		res.Known, err = d.store.Known(ctx, req.Device)
		if err != nil {
			return err
		}
		if req.Action == "accept" {
			*check = comparison{local: data.Local, remote: data.Remote, device: req.Device}
			check.reply, res.Proof, err = authentication.Accept(d.origin, d.key, req.Device, data.Local, data.Remote, data.Commitment, res.Known)
			return err
		}
		if check.invite == nil || check.local != data.Local {
			return pairing.ErrKey
		}
		check.remote, check.device = data.Remote, req.Device
		res.Proof, res.Code, err = check.invite.Reveal(d.key, req.Device, data.Remote, data.Proof, res.Known)
		check.invite = nil
		if err != nil {
			return err
		}
		check.known = res.Known
		check.receipt = res.Proof.Signature
		res.Compare = !res.Known || !data.Proof.Known
		return nil
	}
	return d.approval(ctx, req, res)
}

func (d *Devices) approval(ctx context.Context, req request, res *result) error {
	check := &d.comparison
	data := req.Exchange
	if !check.matches(req) {
		return pairing.ErrKey
	}
	switch req.Action {
	case "compare":
		return d.confirm(ctx, req, res)
	case "matched":
		if !check.viewer || check.receipt == "" || check.allowed {
			return pairing.ErrKey
		}
		if err := d.recheck(ctx); err != nil {
			*check = comparison{}
			return err
		}
		res.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(d.key, check.confirmation()))
		check.allowed = true
	case "checked":
		if err := check.verify(data.Proof.Signature); err != nil {
			return err
		}
	case "consent":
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
	res.Ready = true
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
	check := &d.comparison
	if !check.known {
		return nil
	}
	confirm := d.store.Known
	if check.automatic {
		confirm = d.store.Automatic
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

func (d *Devices) confirm(ctx context.Context, req request, res *result) error {
	check := &d.comparison
	data := req.Exchange
	var err error
	if check.reply == nil {
		return pairing.ErrKey
	}
	res.Code, err = check.reply.Confirm(data.Proof)
	check.reply = nil
	if err != nil {
		return err
	}
	res.Known, err = d.store.Known(ctx, req.Device)
	if err != nil {
		return err
	}
	res.Compare = !res.Known || !data.Proof.Known
	if !res.Compare {
		res.Automatic, err = d.store.Automatic(ctx, req.Device)
		if err != nil {
			return err
		}
	}
	check.receipt = data.Proof.Signature
	check.known, check.automatic = res.Known, res.Automatic
	return nil
}
