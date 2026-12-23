//go:build linux && !android && cgo

package input

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func focusOutput(name string) bool {
	if name == "" || strings.ContainsAny(name, " \t\n\r;,") {
		return false
	}

	const timeout = 500 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	reply, err := exec.CommandContext(ctx, "hyprctl", "dispatch", "focusmonitor", name).Output()

	return err == nil && strings.TrimSpace(string(reply)) == "ok"
}
