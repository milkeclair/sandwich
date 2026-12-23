package authentication

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func compare(input comparison) (string, error) {
	const keyBytes = 32

	raw, err := decode(input.peer, keyBytes)
	if err != nil {
		return "", err
	}

	public, err := ecdh.X25519().NewPublicKey(raw)
	if err != nil {
		return "", pairing.ErrKey
	}

	shared, err := input.key.ECDH(public)
	if err != nil {
		return "", pairing.ErrKey
	}
	defer clear(shared)
	info := record("sandwich/check/v1", input.payload)

	encoded, err := hkdf.Key(sha256.New, shared, nil, info, sha256.Size)
	if err != nil {
		return "", err
	}
	defer clear(encoded)

	return formatCode(encoded)
}

func formatCode(encoded []byte) (string, error) {
	const codes = 1_000_000_000
	// 32ビットの範囲で各コードの出現回数をそろえる。
	const limit = (math.MaxUint32 + 1) / codes * codes

	for len(encoded) >= 4 {
		value := binary.BigEndian.Uint32(encoded)
		if value < limit {
			digits := fmt.Sprintf("%09d", value%codes)

			return digits[:3] + " " + digits[3:6] + " " + digits[6:], nil
		}

		encoded = encoded[4:]
	}

	return "", pairing.ErrKey
}
