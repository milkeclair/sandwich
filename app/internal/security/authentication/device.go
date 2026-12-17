package authentication

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"regexp"
	"strconv"
)

var challenge = regexp.MustCompile("^(host|viewer)/[1-9][0-9]{8}/[a-f0-9-]{36}$")

func Identity(key ed25519.PrivateKey) pairing.Device {
	public := key.Public().(ed25519.PublicKey)
	digest := sha256.Sum256(public)
	id := 100000000 + binary.BigEndian.Uint32(digest[:4])%900000000
	return pairing.Device{ID: strconv.Itoa(int(id)), Key: base64.RawURLEncoding.EncodeToString(public)}
}
func Sign(key ed25519.PrivateKey, origin, request string) (string, error) {
	if !challenge.MatchString(request) {
		return "", pairing.ErrKey
	}
	sig := ed25519.Sign(key, []byte("sandwich/v2/"+origin+request))
	return base64.RawURLEncoding.EncodeToString(sig), nil
}
