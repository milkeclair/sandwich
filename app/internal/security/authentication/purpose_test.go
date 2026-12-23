package authentication

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestDesktopFormat(t *testing.T) {
	desc, pair := signed(t)

	payload, err := json.Marshal([]string{"sandwich/sdp/v1", "https://example.org/", pair.peer.Key, pair.self.Key, desc.Type, desc.Remote, desc.Local, desc.SDP})
	if err != nil {
		t.Fatal(err)
	}

	key, err := pair.peer.PublicKey()
	if err != nil {
		t.Fatal(err)
	}

	sig, err := base64.RawURLEncoding.DecodeString(desc.Signature)
	if err != nil {
		t.Fatal(err)
	}

	if !ed25519.Verify(key, payload, sig) {
		t.Fatal("通常共有の署名形式が変わった")
	}
}

func TestDesktopAsRDP(t *testing.T) {
	desc, pair := signed(t)
	if desc.Verify(Recipient{Purpose: RDP, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("通常共有をRDPとして受理")
	}
}

func TestRDPAsVNC(t *testing.T) {
	desc, pair := signedFor(t, RDP)
	if desc.Verify(Recipient{Purpose: VNC, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("RDPをVNCとして受理")
	}
}

func TestVNCAsDesktop(t *testing.T) {
	desc, pair := signedFor(t, VNC)
	if desc.Verify(Recipient{Purpose: Desktop, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("VNCを通常共有として受理")
	}
}

func TestRDP(t *testing.T) {
	desc, pair := signedFor(t, RDP)
	if err := desc.Verify(Recipient{Purpose: RDP, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}); err != nil {
		t.Fatal(err)
	}
}

func TestVNC(t *testing.T) {
	desc, pair := signedFor(t, VNC)
	if err := desc.Verify(Recipient{Purpose: VNC, Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}); err != nil {
		t.Fatal(err)
	}
}

func TestMissingPurpose(t *testing.T) {
	desc, pair := signed(t)
	if desc.Verify(Recipient{Purpose: "", Origin: "https://example.org/", Self: pair.self, Peer: pair.peer}) == nil {
		t.Fatal("用途未指定で受理")
	}
}

func TestUnknownPurpose(t *testing.T) {
	desc, pair := signed(t)

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := desc.Seal(Sender{Purpose: "other", Origin: "https://example.org/", Key: key, Peer: pair.peer}); err == nil {
		t.Fatal("未対応の用途に署名")
	}
}
