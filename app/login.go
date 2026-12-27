package main

import (
	"os"
	"runtime"
	"slices"
)

// launch はOSのログイン項目から起動した場合に限り、初期設定と新規登録を開始しない。
func (desktop *runtimeState) launch(args []string, preset string) bool {
	if slices.Contains(args, "--on-login") {
		if len(args) != 2 || args[1] != "--on-login" || runtime.GOOS == osAndroid || os.Getenv("SANDWICH_RESTART") == "1" {
			return false
		}

		saved := configured(desktop.file, "")
		if saved == "" {
			return false
		}

		desktop.consoleHandoff = prepareConsole(saved)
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
