//go:build linux && !android

package wailsapi

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestEligibilityWithdrawn(t *testing.T) {
	owner, _ := sharedRegistration(t)
	ctx := t.Context()

	view, err := OpenEligibility(ctx, firstOrigin)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = view.Close() }()

	if err := view.Check(ctx); err != nil {
		t.Fatal(err)
	}

	entries, err := owner.profile.store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}

	change := pairing.Grants{Sealed: owner.profile.sealed, Previous: pairing.Granted(entries)}
	if err := owner.profile.store.SetRecovery(ctx, change); err != nil {
		t.Fatal(err)
	}

	if err := view.Check(ctx); !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal("最後の復旧許可を解除しても照合を続けました", err)
	}
}

func TestEligibilityDetached(t *testing.T) {
	owner, _ := sharedRegistration(t)
	ctx := t.Context()

	view, err := OpenEligibility(ctx, firstOrigin)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = view.Close() }()
	detachRegistration(t, owner.profile.tickets.Dir)

	if err := view.Check(ctx); !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal("移動済みのDBで照合しました", err)
	}
}
