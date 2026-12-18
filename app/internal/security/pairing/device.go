package pairing

import (
	"crypto/ed25519"
	"encoding/base64"
	"regexp"

	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
)

var idPattern = regexp.MustCompile("^" + deviceid.Pattern + "$")

// Device は表示用IDと照合用の公開鍵の組です。
type Device struct {
	ID  string `json:"id"`
	Key string `json:"key"`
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
	if err != nil || FromKey(key) != d {
		return nil, ErrKey
	}
	return key, nil
}
