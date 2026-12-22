package authentication

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// Purpose は受信したメッセージから取り込まず、両端がそれぞれ指定する。
type Purpose string

// 通常共有と復旧で同じ端末鍵を使うため、署名は接続方式ごとに区別する。
const (
	Desktop Purpose = "desktop"
	RDP     Purpose = "rdp"
	VNC     Purpose = "vnc"
)

// Description は今回の双方の乱数と接続情報を一緒に署名するための入力です。
type Description struct {
	Type      string `json:"type"`
	Local     string `json:"local"`
	Remote    string `json:"remote"`
	SDP       string `json:"sdp"`
	Signature string `json:"signature"`
}

func (desc Description) payload(purpose Purpose, origin, sender, recipient string) ([]byte, error) {
	if (desc.Type != "offer" && desc.Type != "answer") || len(desc.Local) != 36 || len(desc.Remote) != 36 || desc.Local == desc.Remote || desc.SDP == "" || len(desc.SDP) > 50000 || sender == recipient {
		return nil, pairing.ErrKey
	}

	var scope string

	switch purpose {
	case Desktop:
		scope = "sandwich/sdp/v1"
	case RDP, VNC:
		scope = "sandwich/sdp/v1/" + string(purpose)
	default:
		return nil, pairing.ErrKey
	}

	return json.Marshal([]string{scope, origin, sender, recipient, desc.Type, desc.Local, desc.Remote, desc.SDP})
}

// Seal は宛先を限定し、別の登録相手への転送を防ぎます。
func (desc Description) Seal(purpose Purpose, origin string, key ed25519.PrivateKey, peer pairing.Device) (string, error) {
	if _, err := peer.PublicKey(); err != nil {
		return "", err
	}

	payload, err := desc.payload(purpose, origin, Identity(key).Key, peer.Key)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, payload)), nil
}

// Verify は受信者の視点で乱数の順序を戻し、登録相手の鍵で検証します。
func (desc Description) Verify(purpose Purpose, origin string, self, peer pairing.Device) error {
	key, err := peer.PublicKey()
	if err != nil {
		return pairing.ErrKey
	}

	signature, err := base64.RawURLEncoding.Strict().DecodeString(desc.Signature)
	if err != nil {
		return pairing.ErrKey
	}

	desc.Local, desc.Remote = desc.Remote, desc.Local

	payload, err := desc.payload(purpose, origin, peer.Key, self.Key)
	if err != nil || !ed25519.Verify(key, payload, signature) {
		return pairing.ErrKey
	}

	return nil
}
