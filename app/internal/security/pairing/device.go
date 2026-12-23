package pairing

import (
	"crypto/ed25519"
	"encoding/base64"
	"regexp"

	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
)

var idPattern = regexp.MustCompile("^" + deviceid.Pattern + "$")

var bindingPattern = regexp.MustCompile("^[0-9a-f]{64}$")

// Device は端末の識別情報と、相手として照合した両端の登録の組を保持します。
type Device struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	Binding string `json:"binding,omitempty"`
}

func (d Device) decode() (ed25519.PublicKey, error) {
	key, err := base64.RawURLEncoding.Strict().DecodeString(d.Key)
	if err != nil || len(key) != ed25519.PublicKeySize || !idPattern.MatchString(d.ID) {
		return nil, ErrKey
	}

	return key, nil
}

// FromKey は仲介サーバーと同じ規則で端末IDを導出します。
func FromKey(key ed25519.PublicKey) Device {
	return Device{ID: deviceid.FromKey(key), Key: base64.RawURLEncoding.EncodeToString(key)}
}

// PublicKey は初回でも仲介先が伝えたIDと鍵の対応を確認します。
func (d Device) PublicKey() (ed25519.PublicKey, error) {
	key, err := d.decode()

	canonical := FromKey(key)
	if err != nil || canonical.ID != d.ID || canonical.Key != d.Key {
		return nil, ErrKey
	}

	return key, nil
}

// Bound は両端の登録識別子を受け取っているか確認します。
func (d Device) Bound() bool {
	return bindingPattern.MatchString(d.Binding)
}
