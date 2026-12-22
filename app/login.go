package main

import (
	"os"
	"runtime"
	"slices"
)

// launch はOSのログイン項目から起動した場合に限り、初期設定と新規登録を開始しない。
func (state *runtimeState) launch(args []string, preset string) bool {
	if slices.Contains(args, "--on-login") {
		if len(args) != 2 || args[1] != "--on-login" || runtime.GOOS == "android" || os.Getenv("SANDWICH_RESTART") == "1" {
			return false
		}

		saved := configured(state.file, "")
		if saved == "" {
			return false
		}

		state.useEndpoint(saved)

		if !state.host.Signals.Resume() {
			state.host.Close()

			return false
		}

		return true
	}

	if runtime.GOOS != "android" {
		preset = configured(state.file, preset)
	}

	if preset != "" {
		state.useEndpoint(preset)
		state.host.Listen()
	}

	return true
}
