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

	d.profile.tickets, d.profile.store = tickets, store
	d.profile.key, d.profile.sealed = key, sealed

	return nil
}

func (d *Devices) rotate(ctx context.Context) error {
	signing := keystore.Signing{Dir: d.profile.tickets.Dir, Root: d.profile.tickets.Key}

	key, sealed, err := signing.Generate()
	if err != nil {
		return err
	}

	if err = d.profile.store.ReplaceIdentity(ctx, d.profile.sealed, sealed); err != nil {
		clear(key)

		return err
	}

	clear(d.profile.key)
	d.profile.key, d.profile.sealed = key, sealed
	d.connection.comparison = comparison{}

	return nil
}
