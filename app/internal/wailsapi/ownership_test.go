package wailsapi

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func competingReceiver(t *testing.T) (*Devices, *Devices, *signaling.Receiver) {
	t.Helper()
	first := registeredReceiver(t)

	receiver, err := first.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal("最初の受付を開始できない", err)
	}

	next := openIdentity(t, first.profile.tickets.Dir, first.profile.tickets.Key)
	next.profile.origin = first.profile.origin

	return first, next, receiver
}

func TestDuplicateReceiver(t *testing.T) {
	_, next, _ := competingReceiver(t)
	if _, err := next.Receiver(t.Context()); !errors.Is(err, signaling.ErrInUse) {
		t.Fatal("同じ登録で二重に待機できる", err)
	}
}

func TestDuplicateHostSignature(t *testing.T) {
	_, next, receiver := competingReceiver(t)
	if _, _, err := next.SignHost(t.Context(), receiver.Device.ID, sampleNonce); !errors.Is(err, signaling.ErrInUse) {
		t.Fatal("別プロセスが同じ受付に署名できる", err)
	}
}

func TestReceiverRelease(t *testing.T) {
	first, next, receiver := competingReceiver(t)
	first.Close()

	current, err := next.Receiver(t.Context())
	if err != nil || current == nil || current.Device != receiver.Device {
		t.Fatal("終了後に同じ登録で再開できない", err)
	}
}

func TestReceiverHandoff(t *testing.T) {
	first, next, receiver := competingReceiver(t)
	next.ownership.handoff = true
	done := make(chan struct{})
	go func() {
		defer close(done)
		time.Sleep(150 * time.Millisecond)
		first.Close()
	}()
	current, err := next.Receiver(t.Context())
	<-done

	if err != nil || current == nil || current.Device != receiver.Device {
		t.Fatal("更新前の受付の終了を待てない", err)
	}
}

func TestCancelHandoff(t *testing.T) {
	_, next, _ := competingReceiver(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()

	next.ownership.handoff = true
	if err := next.reserve(ctx); !errors.Is(err, signaling.ErrInUse) {
		t.Fatal("更新の取り消し後に受付を引き継いだ", err)
	}
}

func TestReceiverProcess(t *testing.T) {
	const variable = "SANDWICH_TEST_RECEIVER_LOCK"
	if os.Getenv(variable) == "1" {
		checkLock(t)

		return
	}

	first := registeredReceiver(t)
	if _, err := first.Receiver(t.Context()); err != nil {
		t.Fatal(err)
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestReceiverProcess$")

	cmd.Dir = first.profile.tickets.Dir

	cmd.Env = append(os.Environ(), variable+"=1")

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
}

func checkLock(t *testing.T) {
	t.Helper()

	file, err := os.OpenFile("receiver.lock", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = file.Close() }()

	if err = lockReceiver(file); !errors.Is(err, signaling.ErrInUse) {
		t.Fatal("別プロセスから同じ登録を使用できる", err)
	}
}
