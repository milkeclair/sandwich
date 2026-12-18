package authentication

import (
	"crypto/ed25519"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func signed(t *testing.T) (Description, pairing.Device, pairing.Device) {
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
	desc.Signature, err = desc.Seal("https://example.org/", sender, Identity(receiver))
	if err != nil {
		t.Fatal(err)
	}
	desc.Local, desc.Remote = desc.Remote, desc.Local
	return desc, Identity(receiver), Identity(sender)
}

func TestPeer(t *testing.T) {
	desc, self, peer := signed(t)
	if err := desc.Verify("https://example.org/", self, peer); err != nil {
		t.Fatal(err)
	}
}

func TestChangedSDP(t *testing.T) {
	desc, self, peer := signed(t)
	desc.SDP += "a=changed"
	if desc.Verify("https://example.org/", self, peer) == nil {
		t.Fatal("改変を受理")
	}
}

func TestReplay(t *testing.T) {
	desc, self, peer := signed(t)
	desc.Local = "12345678-1234-1234-1234-123456789999"
	if desc.Verify("https://example.org/", self, peer) == nil {
		t.Fatal("再利用を受理")
	}
}

func TestUnsigned(t *testing.T) {
	desc, self, peer := signed(t)
	desc.Signature = ""
	if desc.Verify("https://example.org/", self, peer) == nil {
		t.Fatal("署名なし")
	}
}

func TestChangedID(t *testing.T) {
	desc, self, peer := signed(t)
	if peer.ID[0] == '1' {
		peer.ID = "2" + peer.ID[1:]
	} else {
		peer.ID = "1" + peer.ID[1:]
	}
	if desc.Verify("https://example.org/", self, peer) == nil {
		t.Fatal("送信元の端末IDの変更を受理")
	}
}

func TestWrongRecipient(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	desc, _, peer := signed(t)
	peer.ID = ""
	if _, err := desc.Seal("https://example.org/", key, peer); err == nil {
		t.Fatal("宛先のIDがない接続情報に署名")
	}
}
