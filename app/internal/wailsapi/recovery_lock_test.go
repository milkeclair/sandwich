package wailsapi

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestRecoveryLock(t *testing.T) {
	first := registeredReceiver(t)
	first.ownership.standby = true

	if err := first.reserve(t.Context()); err != nil {
		t.Fatal(err)
	}

	next := openIdentity(t, identitySource{dir: first.profile.tickets.Dir, root: first.profile.tickets.Key})
	next.ownership.handoff = false

	if err := next.reserve(t.Context()); !errors.Is(err, signaling.ErrHandoff) {
		t.Fatal("復旧受付の占有を識別できません", err)
	}
}

func TestRecoveryExit(t *testing.T) {
	first := registeredReceiver(t)
	first.ownership.standby = true

	if err := first.reserve(t.Context()); err != nil {
		t.Fatal(err)
	}

	source := identitySource{dir: first.profile.tickets.Dir, root: first.profile.tickets.Key}
	next := openIdentity(t, source)
	other := openIdentity(t, source)
	first.Close()

	if err := next.reserve(t.Context()); err != nil {
		t.Fatal(err)
	}

	other.ownership.handoff = false

	if err := other.reserve(t.Context()); !errors.Is(err, signaling.ErrInUse) || errors.Is(err, signaling.ErrHandoff) {
		t.Fatal("終了済みの復旧受付を待ちました", err)
	}
}
