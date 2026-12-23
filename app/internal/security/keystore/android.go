//go:build android

package keystore

import "crypto/ed25519"

var seed [32]byte

func SetSeed(material [32]byte) { seed = material }

func Load(string, bool) (ed25519.PrivateKey, error) {
	if seed == [32]byte{} {
		return nil, ErrLocked
	}

	key := ed25519.NewKeyFromSeed(seed[:])
	clear(seed[:])

	return key, nil
}
