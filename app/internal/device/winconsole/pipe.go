package winconsole

import (
	"encoding/hex"
	"strings"
)

const (
	pipePrefix             = `\\.\pipe\sandwich-console-`
	signInPipePrefix       = `\\.\pipe\sandwich-signin-`
	consentPipePrefix      = `\\.\pipe\sandwich-consent-`
	consentCompanionPrefix = `\\.\pipe\sandwich-console-consent-`
	pipeNonceSize          = 16
)

func IsLocalConsolePipePath(path string) bool {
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

func consentCompanionPath(normal string) (string, bool) {
	if !IsLocalConsolePipePath(normal) {
		return "", false
	}

	return consentCompanionPrefix + strings.TrimPrefix(normal, pipePrefix), true
}

// ConsoleRoundPath returns the local pipe name for a round negotiated on a verified companion pipe.
func ConsoleRoundPath(nonce [pipeNonceSize]byte) string {
	return pipePrefix + hex.EncodeToString(nonce[:])
}
