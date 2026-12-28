//go:build freerdp && cgo

package main

import (
	"encoding/json"
	"runtime"
	"strings"
)

func (desktop *runtimeState) isHandoffCancelled(input webMessage) bool {
	if !allowed(input, sender{platform: runtime.GOOS, token: desktop.token}) {
		return false
	}

	raw, ok := strings.CutPrefix(input.text, "sandwich:"+desktop.token+":signal:")
	if !ok {
		return false
	}

	var command struct{ Action string }

	return json.Unmarshal([]byte(raw), &command) == nil && command.Action == "close"
}
