package authentication

import (
	"crypto/ed25519"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type endpoints struct {
	self, peer pairing.Device
}

func signed(t *testing.T) (Description, endpoints) {
	t.Helper()

	return signedFor(t, Desktop)
}

func signedFor(t *testing.T, purpose Purpose) (Description, endpoints) {
	t.Helper()

	_, sender, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	_, receiver, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	desc := Description{Type: "offer", SDP: "v=0\r\n", Local: "12345678-1234-1234-1234-123456789012", Remote: "12345678-1234-1234-1234-123456789013"}

	desc.Signature, err = desc.Seal(Sender{Purpose: purpose, Origin: "https://example.org/", Key: sender, Peer: Identity(receiver)})
	if err != nil {
		t.Fatal(err)
	}

	desc.Local, desc.Remote = desc.Remote, desc.Local

	return desc, endpoints{self: Identity(receiver), peer: Identity(sender)}
}

func TestPeer(t *testing.T) {
	desc, pair := signed(t)
	if err := desc.Verify(Recipient{Purpose: Desktop, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}); err != nil {
		t.Fatal(err)
	}
}

func TestChangedSDP(t *testing.T) {
	desc, pair := signed(t)

	desc.SDP += "a=changed"
	if desc.Verify(Recipient{Purpose: Desktop, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("改変を受理")
	}
}

func TestPhysicalSignInSignatureHasSeparateScope(t *testing.T) {
	desc, pair := signedFor(t, PhysicalSignIn)

	recipient := Recipient{Purpose: PhysicalSignIn, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}
	if err := desc.Verify(recipient); err != nil {
		t.Fatal("物理サインインの署名が有効にならない", err)
	}

	for _, purpose := range []Purpose{Desktop, RDP, VNC} {
		recipient.Purpose = purpose
		if desc.Verify(recipient) == nil {
			t.Fatalf("物理サインインの署名を %s で使い回せた", purpose)
		}
	}
}

func TestReplay(t *testing.T) {
	desc, pair := signed(t)

	desc.Local = "12345678-1234-1234-1234-123456789999"
	if desc.Verify(Recipient{Purpose: Desktop, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("再利用を受理")
	}
}

func TestUnsigned(t *testing.T) {
	desc, pair := signed(t)

	desc.Signature = ""
	if desc.Verify(Recipient{Purpose: Desktop, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("署名なし")
	}
}

func TestChangedID(t *testing.T) {
	desc, pair := signed(t)
	if pair.peer.ID[0] == 'A' {
		pair.peer.ID = "B" + pair.peer.ID[1:]
	} else {
		pair.peer.ID = "A" + pair.peer.ID[1:]
	}

	if desc.Verify(Recipient{Purpose: Desktop, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("送信元の端末IDの変更を受理")
	}
}

func TestWrongRecipient(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	desc, pair := signed(t)

	pair.peer.ID = ""
	if _, err := desc.Seal(Sender{Purpose: Desktop, Origin: "https://example.org/", Key: key, Peer: pair.peer}); err == nil {
		t.Fatal("宛先のIDがない接続情報に署名")
	}
}
