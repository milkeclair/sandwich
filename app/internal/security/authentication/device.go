package authentication

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"regexp"
	"strconv"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

var challenge = regexp.MustCompile("^(host|viewer)/[1-9][0-9]{8}/[a-f0-9-]{36}$")

const (
	firstID = 100000000
	idCount = 900000000
)

// Identity は公開鍵から表示用の9桁を導出します。
func Identity(key ed25519.PrivateKey) pairing.Device {
	public := key.Public().(ed25519.PublicKey)
	digest := sha256.Sum256(public)
	id := firstID + binary.BigEndian.Uint32(digest[:4])%idCount
	return pairing.Device{ID: strconv.Itoa(int(id)), Key: base64.RawURLEncoding.EncodeToString(public)}
}

// Sign は接続先と役割を含めて署名し、別用途への転用を防ぎます。
func Sign(key ed25519.PrivateKey, origin, request string) (string, error) {
	if !challenge.MatchString(request) {
		return "", pairing.ErrKey
	}
	sig := ed25519.Sign(key, []byte("sandwich/v2/"+origin+request))
	return base64.RawURLEncoding.EncodeToString(sig), nil
}
