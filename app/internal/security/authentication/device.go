package authentication

import (
	"crypto/ed25519"
	"encoding/base64"
	"regexp"

	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

var challenge = regexp.MustCompile("^(host|viewer)/" + deviceid.Pattern + "/[a-f0-9-]{36}$")

// Identity は公開鍵から端末IDを導出します。
func Identity(key ed25519.PrivateKey) pairing.Device {
	public, ok := key.Public().(ed25519.PublicKey)
	if !ok {
		panic("ed25519: unexpected public key type")
	}

	return pairing.FromKey(public)
}

type Registration struct {
	Key     ed25519.PrivateKey
	Origin  string
	Request string
}

// Sign は接続先と役割を含めて署名し、別用途への転用を防ぎます。
func Sign(input Registration) (string, error) {
	if !challenge.MatchString(input.Request) {
		return "", pairing.ErrKey
	}

	sig := ed25519.Sign(input.Key, []byte("sandwich/registration/v1/"+input.Origin+input.Request))

	return base64.RawURLEncoding.EncodeToString(sig), nil
}
