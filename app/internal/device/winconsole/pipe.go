//go:build windows && amd64

package winconsole

import (
	"encoding/hex"
	"strings"
)

const (
	pipePrefix        = `\\.\pipe\sandwich-console-`
	loginPipePrefix   = `\\.\pipe\sandwich-signin-`
	consentPipePrefix = `\\.\pipe\sandwich-consent-`
	pipeNonceSize     = 16
)

func IsConsolePipe(path string) bool {
	return validPipePath(path, pipePrefix)
}

func validPipePath(path, prefix string) bool {
	nonce, ok := strings.CutPrefix(path, prefix)
	if !ok || len(nonce) != hex.EncodedLen(pipeNonceSize) {
		return false
	}

	_, err := hex.DecodeString(nonce)

	return err == nil
}

// ConsoleRoundPath returns the local pipe name for a round negotiated on a verified companion pipe.
func ConsoleRoundPath(nonce [pipeNonceSize]byte) string {
	return pipePrefix + hex.EncodeToString(nonce[:])
}
