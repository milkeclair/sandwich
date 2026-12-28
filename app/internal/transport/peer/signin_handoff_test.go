package peer

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

func physicalSignInStreams(t *testing.T) (*Stream, *Stream, context.Context) {
	t.Helper()
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.PhysicalSignIn, authentication.PhysicalSignIn
	first, second := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	t.Cleanup(cancel)

	sender, receiver := openSignInTestStreams(t, ctx, first, second)

	return sender, receiver, ctx
}

func openSignInTestStreams(t *testing.T, ctx context.Context, first, second *Link) (*Stream, *Stream) {
	t.Helper()

	sender, err := first.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	receiver, err := second.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	return sender, receiver
}

func TestPhysicalSignInHandoffRequiresConfirmedNotice(t *testing.T) {
	sender, receiver, ctx := physicalSignInStreams(t)

	local := receiver.link.recovery.Local
	if _, confirmed, ok := receiver.link.PhysicalSignInTarget(local); !ok || confirmed {
		t.Fatal("サインイン通知前に引き継ぎを確定した")
	}

	readDone := make(chan error, 1)
	go func() {
		readDone <- sender.ReceivePhysicalSignInInput(ctx, func(signininput.Action) error { return pairing.ErrKey })
	}()
	confirmPhysicalSignIn(t, ctx, sender, receiver)

	if err := <-readDone; err != nil {
		t.Fatal(err)
	}

	if target, confirmed, ok := receiver.link.PhysicalSignInTarget(local); !ok || !confirmed || target != sender.link.recovery.Self {
		t.Fatal("通知を照合した相手を引き継げなかった")
	}
}

func TestPhysicalSignInInputAndCompletionShareAuthenticatedStream(t *testing.T) {
	sender, receiver, ctx := physicalSignInStreams(t)
	input := make(chan signininput.Action, 2)
	done := make(chan error, 1)
	go func() {
		done <- sender.ReceivePhysicalSignInInput(ctx, func(action signininput.Action) error {
			input <- action

			return nil
		})
	}()

	want := signininput.Action{Kind: "text", Text: "@"}
	if err := receiver.SendPhysicalSignInAction(ctx, want); err != nil {
		t.Fatal(err)
	}

	select {
	case got := <-input:
		if got != want {
			t.Fatal("照合済みの操作が一致しなかった")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}

	confirmPhysicalSignIn(t, ctx, sender, receiver)

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	if err := receiver.SendPhysicalSignInAction(ctx, want); !errors.Is(err, ErrClosed) {
		t.Fatal("サインイン完了後に入力を送れた", err)
	}
}

func confirmPhysicalSignIn(t *testing.T, ctx context.Context, sender, receiver *Stream) {
	t.Helper()

	notified := make(chan error, 1)
	go func() { notified <- sender.NotifyPhysicalSignInComplete(ctx) }()

	if err := receiver.WaitPhysicalSignInComplete(ctx); err != nil {
		t.Fatal(err)
	}

	if err := <-notified; err != nil {
		t.Fatal(err)
	}
}

func TestPhysicalSignInRejectsInputAfterWithdrawal(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.PhysicalSignIn, authentication.PhysicalSignIn
	first, second := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	receiver, err := first.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	sender, err := second.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	if err := host.store.Revoke(ctx, host.setup.Target); err != nil {
		t.Fatal(err)
	}

	if err := sender.SendPhysicalSignInAction(ctx, signininput.Action{Kind: "key", Code: "Enter"}); err != nil {
		t.Fatal(err)
	}

	err = receiver.ReceivePhysicalSignInInput(ctx, func(signininput.Action) error {
		t.Error("復旧許可の撤回後に操作を受け入れた")

		return nil
	})
	if !errors.Is(err, pairing.ErrKey) {
		t.Fatal("復旧許可の撤回を検出できなかった", err)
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
