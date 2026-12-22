//go:build !windows && ((!darwin && !linux) || !cgo || ios) && !android

package keystore

import "crypto/ed25519"

func Load(string, bool) (ed25519.PrivateKey, error) { return nil, ErrLocked }
