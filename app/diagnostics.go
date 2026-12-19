package main

import (
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (state *runtimeState) saveLog(win application.Window, text string) {
	choose := state.app.Dialog.SaveFile().AttachToWindow(win).SetFilename("sandwich.log").PromptForSingleSelection
	result := exportLog(text, choose)
	win.ExecJS("window.saveReply?.('" + result + "')")
}

func exportLog(text string, choose func() (string, error)) string {
	if text == "" || len(text) > 256*1024 || strings.ContainsRune(text, 0) {
		return "failed"
	}
	path, err := choose()
	if err != nil {
		return "failed"
	}
	if path == "" {
		return "cancelled"
	}
	if os.WriteFile(path, []byte(text), 0o600) != nil {
		return "failed"
	}
	return "saved"
}
