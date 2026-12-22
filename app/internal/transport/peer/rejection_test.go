package peer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestOtherPurpose(t *testing.T) {
	host, viewer := devices(t)
	viewer.setup.Purpose = authentication.VNC

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestOtherSigner(t *testing.T) {
	host, viewer := devices(t)

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	offer.Signature, err = offer.Seal(authentication.Sender{Purpose: host.setup.Purpose, Origin: host.setup.Origin, Key: device(t, "c").key, Peer: viewer.setup.Self})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestRevoked(t *testing.T) {
	host, viewer := devices(t)

	first, _ := exchange(t, host, viewer)
	if err := host.store.Revoke(t.Context(), host.setup.Target); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if _, err := first.Open(ctx, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestManualApproval(t *testing.T) {
	host, _ := devices(t)
	if err := host.store.SetApproval(t.Context(), pairing.Approval{Device: host.setup.Target, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if _, err := NewLink(t.Context(), host.setup); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestBeforeAnswer(t *testing.T) {
	host, _ := devices(t)
	if _, err := host.link(t).Open(t.Context(), authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestChangedAnswer(t *testing.T) {
	host, viewer := devices(t)
	first, second := host.link(t), viewer.link(t)

	offer, err := first.Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	answer, err := second.Answer(t.Context(), viewer.key, offer)
	if err != nil {
		t.Fatal(err)
	}

	answer.SDP += "\r\n"
	if err := first.Accept(t.Context(), answer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestEarlierOffer(t *testing.T) {
	host, viewer := devices(t)

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	viewer.setup.Local = strings.Repeat("c", 36)
	if _, err := viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}
