package signaling

import (
	"crypto/ed25519"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestReceiverOtherDevice(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	other, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := Owned{Device: pairing.FromKey(other), Generation: "0123456789abcdef0123456789abcdef"}

	directory := Directory{Key: key}
	if err = directory.SetReceiver(t.Context(), device, !device.Receiver); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("他端末の受信登録を送信前に拒否できません: %v", err)
	}
}

func TestReceiverMissingGeneration(t *testing.T) {
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := Owned{Device: pairing.FromKey(public)}

	directory := Directory{Key: key}
	if err = directory.SetReceiver(t.Context(), device, !device.Receiver); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("世代のない受信登録を拒否できません: %v", err)
	}
}
