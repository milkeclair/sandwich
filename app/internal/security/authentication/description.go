package authentication

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// Description は今回の双方の乱数と接続情報を一緒に署名するための入力です。
type Description struct {
	Type      string `json:"type"`
	Local     string `json:"local"`
	Remote    string `json:"remote"`
	SDP       string `json:"sdp"`
	Signature string `json:"signature"`
}

func (desc Description) payload(origin, from, to string) ([]byte, error) {
	if (desc.Type != "offer" && desc.Type != "answer") || len(desc.Local) != 36 || len(desc.Remote) != 36 || desc.Local == desc.Remote || desc.SDP == "" || len(desc.SDP) > 50000 || from == to {
		return nil, pairing.ErrKey
	}
	return json.Marshal([]string{"sandwich/sdp/v1", origin, from, to, desc.Type, desc.Local, desc.Remote, desc.SDP})
}

// Seal は宛先を限定し、別の登録相手への転送を防ぎます。
func (desc Description) Seal(origin string, key ed25519.PrivateKey, peer pairing.Device) (string, error) {
	payload, err := desc.payload(origin, Identity(key).Key, peer.Key)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, payload)), nil
}

// Verify は受信者の視点で乱数の順序を戻し、登録相手の鍵で検証します。
func (desc Description) Verify(origin string, self, peer pairing.Device) error {
	key, err := base64.RawURLEncoding.Strict().DecodeString(peer.Key)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return pairing.ErrKey
	}
	signature, err := base64.RawURLEncoding.Strict().DecodeString(desc.Signature)
	if err != nil {
		return pairing.ErrKey
	}
	desc.Local, desc.Remote = desc.Remote, desc.Local
	payload, err := desc.payload(origin, peer.Key, self.Key)
	if err != nil || !ed25519.Verify(key, payload, signature) {
		return pairing.ErrKey
	}
	return nil
}
