package wailsapi

import (
	"crypto/ed25519"
	"encoding/base64"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// 操作側の開示署名は双方の一時鍵、端末鍵、乱数、仲介先に結び付いている。
func (check *comparison) confirmation() []byte {
	return []byte("sandwich/checked/v1/" + check.proof.receipt)
}

func (check *comparison) verify(signature string) error {
	if check.side.viewer || check.proof.receipt == "" || check.proof.checked {
		return pairing.ErrKey
	}

	pub, err := check.side.device.PublicKey()
	if err != nil {
		return err
	}

	sig, err := base64.RawURLEncoding.Strict().DecodeString(signature)
	if err != nil || !ed25519.Verify(pub, check.confirmation(), sig) {
		return pairing.ErrKey
	}

	check.proof.checked = true

	return nil
}
