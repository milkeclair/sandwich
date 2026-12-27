package peer

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func physicalSignInStreams(t *testing.T) (*Stream, *Stream, context.Context) {
	t.Helper()
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.PhysicalSignIn, authentication.PhysicalSignIn
	first, second := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	t.Cleanup(cancel)
	sender, err := first.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := second.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}
	return sender, receiver, ctx
}

func TestPhysicalSignInHandoffRequiresConfirmedNotice(t *testing.T) {
	sender, receiver, ctx := physicalSignInStreams(t)
	local := receiver.link.recovery.Local
	if _, confirmed, ok := receiver.link.PhysicalSignInTarget(local); !ok || confirmed {
		t.Fatal("サインイン通知前に引き継ぎを確定した")
	}
	result := make(chan error, 1)
	go func() { result <- sender.NotifyPhysicalSignInComplete(ctx) }()
	if err := receiver.WaitPhysicalSignInComplete(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if target, confirmed, ok := receiver.link.PhysicalSignInTarget(local); !ok || !confirmed || target != sender.link.recovery.Self {
		t.Fatal("通知を照合した相手を引き継げなかった")
	}
}

func TestPhysicalSignInHandoffRejectsUnexpectedNotice(t *testing.T) {
	sender, receiver, ctx := physicalSignInStreams(t)
	if _, err := sender.Write([]byte{signInAcknowledged}); err != nil {
		t.Fatal(err)
	}
	if err := receiver.WaitPhysicalSignInComplete(ctx); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("誤った通知を受理した", err)
	}
	if _, confirmed, _ := receiver.link.PhysicalSignInTarget(receiver.link.recovery.Local); confirmed {
		t.Fatal("誤った通知で引き継ぎを確定した")
	}
}
