package peer

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type loginStreams struct {
	ctx              context.Context
	sender, receiver *Stream
}

func consoleLoginStreams(t *testing.T) loginStreams {
	t.Helper()
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.PhysicalSignIn, authentication.PhysicalSignIn
	first, second := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	t.Cleanup(cancel)

	return openLoginStreams(t, links{ctx: ctx, first: first, second: second})
}

type links struct {
	ctx           context.Context
	first, second *Link
}

func openLoginStreams(t *testing.T, endpoints links) loginStreams {
	t.Helper()

	ctx := endpoints.ctx

	sender, err := endpoints.first.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	receiver, err := endpoints.second.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	return loginStreams{ctx: ctx, sender: sender, receiver: receiver}
}

func TestUnconfirmedHandoff(t *testing.T) {
	pair := consoleLoginStreams(t)
	ctx := pair.ctx
	sender, receiver := pair.sender, pair.receiver

	local := receiver.link.recovery.Local
	if target, ok := receiver.link.ConsoleLoginTarget(local); !ok || target.Confirmed {
		t.Fatal("サインイン通知前に引き継ぎを確定した")
	}

	readDone := make(chan error, 1)
	go func() {
		readDone <- sender.ReceiveLoginInput(ctx, func(signininput.Action) error { return pairing.ErrKey })
	}()
	confirmConsoleLogin(t, pair)

	if err := <-readDone; err != nil {
		t.Fatal(err)
	}

	if target, ok := receiver.link.ConsoleLoginTarget(local); !ok || !target.Confirmed || target.Device != sender.link.recovery.Self {
		t.Fatal("通知を照合した相手を引き継げなかった")
	}
}

func TestAuthenticatedStream(t *testing.T) {
	pair := consoleLoginStreams(t)
	ctx := pair.ctx
	sender, receiver := pair.sender, pair.receiver
	input := make(chan signininput.Action, 2)
	done := make(chan error, 1)
	go func() {
		done <- sender.ReceiveLoginInput(ctx, func(action signininput.Action) error {
			input <- action

			return nil
		})
	}()

	want := signininput.Action{Kind: "text", Text: "@"}
	if err := receiver.SendLoginAction(ctx, want); err != nil {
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

	confirmConsoleLogin(t, pair)

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	if err := receiver.SendLoginAction(ctx, want); !errors.Is(err, ErrClosed) {
		t.Fatal("サインイン完了後に入力を送れた", err)
	}
}

func confirmConsoleLogin(t *testing.T, pair loginStreams) {
	t.Helper()

	ctx := pair.ctx

	notified := make(chan error, 1)
	go func() { notified <- pair.sender.NotifyConsoleLogin(ctx) }()

	if err := pair.receiver.AwaitConsoleLogin(ctx); err != nil {
		t.Fatal(err)
	}

	if err := <-notified; err != nil {
		t.Fatal(err)
	}
}

func TestWithdrawnInput(t *testing.T) {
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

	if err := sender.SendLoginAction(ctx, signininput.Action{Kind: "key", Code: "Enter"}); err != nil {
		t.Fatal(err)
	}

	err = receiver.ReceiveLoginInput(ctx, func(signininput.Action) error {
		t.Error("復旧許可の撤回後に操作を受け入れた")

		return nil
	})
	if !errors.Is(err, pairing.ErrKey) {
		t.Fatal("復旧許可の撤回を検出できなかった", err)
	}
}

func TestUnexpectedNotice(t *testing.T) {
	pair := consoleLoginStreams(t)
	ctx := pair.ctx
	sender, receiver := pair.sender, pair.receiver

	if _, err := sender.Write([]byte{signInAcknowledged}); err != nil {
		t.Fatal(err)
	}

	if err := receiver.AwaitConsoleLogin(ctx); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("誤った通知を受理した", err)
	}

	if target, _ := receiver.link.ConsoleLoginTarget(receiver.link.recovery.Local); target.Confirmed {
		t.Fatal("誤った通知で引き継ぎを確定した")
	}
}
