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
	Desktop        Purpose = "desktop"
	RDP            Purpose = "rdp"
	VNC            Purpose = "vnc"
	PhysicalSignIn Purpose = "physical-signin"
)

// IsRecovery は通常共有から分離した復旧用の方式かを返す。
func (purpose Purpose) IsRecovery() bool {
	return purpose == RDP || purpose == VNC || purpose == PhysicalSignIn
}

// Description は今回の双方の乱数と接続情報を一緒に署名するための入力です。
type Description struct {
	Type      string `json:"type"`
	Local     string `json:"local"`
	Remote    string `json:"remote"`
	SDP       string `json:"sdp"`
	Signature string `json:"signature"`
}

type Sender struct {
	Purpose Purpose
	Origin  string
	Key     ed25519.PrivateKey
	Peer    pairing.Device
}

type Recipient struct {
	Purpose Purpose
	Origin  string
	Self    pairing.Device
	Peer    pairing.Device
}

type route struct {
	purpose   Purpose
	origin    string
	sender    string
	recipient string
}

func (desc Description) payload(path route) ([]byte, error) {
	if (desc.Type != "offer" && desc.Type != "answer") || len(desc.Local) != 36 || len(desc.Remote) != 36 || desc.Local == desc.Remote || desc.SDP == "" || len(desc.SDP) > 50000 || path.sender == path.recipient {
		return nil, pairing.ErrKey
	}

	var scope string

	switch {
	case path.purpose == Desktop:
		scope = "sandwich/sdp/v1"
	case path.purpose.IsRecovery():
		scope = "sandwich/sdp/v1/" + string(path.purpose)
	default:
		return nil, pairing.ErrKey
	}

	return json.Marshal([]string{scope, path.origin, path.sender, path.recipient, desc.Type, desc.Local, desc.Remote, desc.SDP})
}

// Seal は宛先を限定し、別の登録相手への転送を防ぎます。
func (desc Description) Seal(from Sender) (string, error) {
	if _, err := from.Peer.PublicKey(); err != nil {
		return "", err
	}

	payload, err := desc.payload(route{purpose: from.Purpose, origin: from.Origin, sender: Identity(from.Key).Key, recipient: from.Peer.Key})
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(from.Key, payload)), nil
}

// Verify は受信者の視点で乱数の順序を戻し、登録相手の鍵で検証します。
func (desc Description) Verify(recipient Recipient) error {
	key, err := recipient.Peer.PublicKey()
	if err != nil {
		return pairing.ErrKey
	}

	signature, err := base64.RawURLEncoding.Strict().DecodeString(desc.Signature)
	if err != nil {
		return pairing.ErrKey
	}

	desc.Local, desc.Remote = desc.Remote, desc.Local

	payload, err := desc.payload(route{purpose: recipient.Purpose, origin: recipient.Origin, sender: recipient.Peer.Key, recipient: recipient.Self.Key})
	if err != nil || !ed25519.Verify(key, payload, signature) {
		return pairing.ErrKey
	}

	return nil
}
