package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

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
