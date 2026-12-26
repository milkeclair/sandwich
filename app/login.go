package main

import (
	"os"
	"runtime"
	"slices"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

// launch はOSのログイン項目から起動した場合に限り、初期設定と新規登録を開始しない。
func (desktop *runtimeState) launch(args []string, preset string) bool {
	if slices.Contains(args, "--rdp-session") {
		return desktop.launchRDP(args, preset)
	}

	if slices.Contains(args, "--on-login") {
		if len(args) != 2 || args[1] != "--on-login" || runtime.GOOS == osAndroid || os.Getenv("SANDWICH_RESTART") == "1" {
			return false
		}

		saved := configured(desktop.file, "")
		if saved == "" {
			return false
		}

		desktop.useEndpoint(saved)

		if !desktop.host.Signals.Resume() {
			desktop.host.Close()

			return false
		}

		return true
	}

	if runtime.GOOS != osAndroid {
		preset = configured(desktop.file, preset)
	}

	if preset != "" {
		desktop.useEndpoint(preset)
		desktop.host.Listen()
	}

	return true
}

func (desktop *runtimeState) launchRDP(args []string, preset string) bool {
	if len(args) != 2 || args[1] != "--rdp-session" || runtime.GOOS != osWindows ||
		os.Getenv("SANDWICH_RESTART") == "1" || !input.CanApprove() {
		return false
	}

	saved := configured(desktop.file, preset)
	if saved == "" {
		return false
	}

	desktop.rdpSession = true
	desktop.useEndpoint(saved)
	desktop.host.Listen()

	return true
}
