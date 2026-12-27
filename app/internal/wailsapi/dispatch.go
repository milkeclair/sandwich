package wailsapi

import (
	"context"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

type operation struct {
	req   request
	reply *result
	busy  bool
}

func (d *Devices) dispatch(ctx context.Context, call operation) error {
	req, reply := call.req, call.reply
	var err error
	reply.Self = authentication.Identity(d.profile.key)

	switch req.Action {
	case "begin", "list":
		// 画面の起動前に自動許可した端末の再接続先を、初期表示で消さない。
		if req.Action == "begin" && !d.connection.comparison.progress.started {
			d.connection.recovery.Reset(req.Device, req.Exchange.Local)
		}

		reply.Devices, err = d.profile.store.List(ctx)
	case "invite", actionAccept, actionCompare, "matched", actionChecked, actionConsent, "discard":
		err = d.compare(ctx, req, reply)
	case "sign":
		return d.signViewer(ctx, call)
	case "seal", "verify":
		return d.authenticate(call)
	case "known", "retry":
		return d.lookup(ctx, call)
	default:
		return d.settings(ctx, call)
	}

	return err
}

func (d *Devices) settings(ctx context.Context, call operation) error {
	req := call.req
	switch req.Action {
	case "auto", "confirm":
		if call.busy {
			return pairing.ErrKey
		}

		return d.profile.store.SetApproval(ctx, pairing.Approval{Device: req.Device, Automatic: req.Action == "auto"})
	case "register", "video":
		return d.viewerSettings(ctx, call)
	case "revoke":
		return d.profile.store.Revoke(ctx, req.Device)
	default:
		return pairing.ErrKey
	}
}

func (d *Devices) lookup(ctx context.Context, call operation) error {
	req, reply := call.req, call.reply

	known, err := d.profile.store.Known(ctx, req.Device)
	if err != nil || !known {
		return err
	}

	reply.Known = true
	if req.Action == "retry" {
		reply.Retry = d.connection.recovery.Next(session.Failure{Peer: req.Device, Local: req.Exchange.Local, Reason: req.Exchange.Reason})
	} else {
		reply.Automatic, err = d.profile.store.Automatic(ctx, req.Device)
	}

	return err
}

func (d *Devices) authenticate(call operation) error {
	req, reply := call.req, call.reply
	var err error

	switch req.Action {
	case "seal":
		if !d.connection.comparison.side.viewer || req.Description.Type != "answer" || !d.connection.comparison.proof.verified || !d.connection.comparison.permits(req) {
			return pairing.ErrKey
		}

		reply.Signature, err = req.Description.Seal(authentication.Sender{Purpose: authentication.Desktop, Origin: d.profile.origin, Key: d.profile.key, Peer: req.Device})
	case "verify":
		if !d.connection.comparison.side.viewer || req.Description.Type != offerType || !d.connection.comparison.permits(req) {
			return pairing.ErrKey
		}

		err = req.Description.Verify(authentication.Recipient{Purpose: authentication.Desktop, Origin: d.profile.origin, Self: reply.Self, Peer: req.Device})
		d.connection.comparison.proof.verified = err == nil
	default:
		return pairing.ErrKey
	}

	return err
}

func (d *Devices) signViewer(ctx context.Context, call operation) error {
	req, reply := call.req, call.reply
	var err error

	if !strings.HasPrefix(req.Challenge, "viewer/") {
		return pairing.ErrKey
	}

	reply.Nickname, err = d.profile.store.Nickname(ctx)
	if err != nil {
		return err
	}

	reply.Signature, err = authentication.Sign(authentication.Registration{Key: d.profile.key, Origin: d.profile.origin, Request: req.Challenge})

	return err
}
