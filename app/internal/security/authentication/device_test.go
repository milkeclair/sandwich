package authentication

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
)

func TestTarget(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)

	signature, err := Sign(Registration{Key: key, Origin: "https://test.example/", Request: "viewer/ABCD-EFGH-JKMN/12345678-1234-1234-1234-123456789012"})
	if err != nil {
		t.Fatal(err)
	}

	raw, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || !ed25519.Verify(pub, []byte("sandwich/registration/v1/https://test.example/viewer/ABCD-EFGH-JKMN/12345678-1234-1234-1234-123456789012"), raw) {
		t.Fatal("署名不一致")
	}
}

func TestOtherRole(t *testing.T) {
	_, key, _ := ed25519.GenerateKey(nil)
	if _, err := Sign(Registration{Key: key, Origin: "https://test.example/", Request: "admin/ABCD-EFGH-JKMN/12345678-1234-1234-1234-123456789012"}); err == nil {
		t.Fatal("未知の役割")
	}
}
