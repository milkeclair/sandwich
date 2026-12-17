//go:build !windows && (!darwin || !cgo || ios)

package keystore

import "crypto/ed25519"

func Load(string) (ed25519.PrivateKey, error) { return nil, ErrLocked }
