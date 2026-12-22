package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func (d *Devices) restore(ctx context.Context, store pairing.Store, tickets keystore.Tickets) error {
	sealed, err := store.Identity(ctx)
	if err != nil {
		return err
	}

	signing := keystore.Signing{Dir: tickets.Dir, Root: tickets.Key}

	key, err := signing.Open(sealed)
	if err != nil {
		return err
	}

	d.tickets, d.store = tickets, store
	d.key, d.sealed = key, sealed

	return nil
}

func (d *Devices) rotate(ctx context.Context) error {
	signing := keystore.Signing{Dir: d.tickets.Dir, Root: d.tickets.Key}

	key, sealed, err := signing.Generate()
	if err != nil {
		return err
	}

	if err = d.store.ReplaceIdentity(ctx, d.sealed, sealed); err != nil {
		clear(key)

		return err
	}

	clear(d.key)
	d.key, d.sealed = key, sealed
	d.comparison = comparison{}

	return nil
}
