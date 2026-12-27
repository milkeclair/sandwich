package winconsole

import (
	"encoding/hex"
	"strings"
)

const pipePrefix = `\\.\pipe\sandwich-console-`
const pipeNonceSize = 16

func IsLocalConsolePipePath(path string) bool {
	nonce, ok := strings.CutPrefix(path, pipePrefix)
	if !ok || len(nonce) != hex.EncodedLen(pipeNonceSize) {
		return false
	}

	_, err := hex.DecodeString(nonce)
	return err == nil
}
