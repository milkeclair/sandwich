package main

import (
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	logLimit     = 256 * 1024
	metricsLimit = 1024 * 1024
)

type export struct {
	text  string
	name  string
	limit int
}

func (desktop *runtimeState) handleOutput(win application.Window, msg string) bool {
	if desktop.syncText(win, msg) {
		return true
	}

	if text, ok := strings.CutPrefix(msg, "sandwich:save:"); ok {
		// 保存先を選んでいる間も、接続と切断のメッセージを処理する。
		go desktop.saveLog(win, export{text: text, name: "sandwich.log", limit: logLimit})

		return true
	}

	if text, ok := strings.CutPrefix(msg, "sandwich:metrics:"); ok {
		go desktop.saveLog(win, export{text: text, name: "sandwich.jsonl", limit: metricsLimit})

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:copy:"); ok {
		if reply := copyReply(raw, desktop.app.Clipboard.SetText); reply != "" {
			win.ExecJS(reply)
		}

		return true
	}

	return false
}

func (desktop *runtimeState) saveLog(win application.Window, output export) {
	choose := desktop.app.Dialog.SaveFile().AttachToWindow(win).SetFilename(output.name).PromptForSingleSelection
	result := output.save(choose)
	win.ExecJS("window.saveReply?.('" + result + "')")
}

func (output export) save(choose func() (string, error)) string {
	text := output.text
	if text == "" || len(text) > output.limit || strings.ContainsRune(text, 0) {
		return saveFailed
	}

	path, err := choose()
	if err != nil {
		// Windows版Wailsの取り消しエラーはinternalにあり、errors.Isで参照できない。
		if err.Error() == "cancelled by user" {
			return "cancelled"
		}

		return saveFailed
	}

	if path == "" {
		return "cancelled"
	}

	const ownerOnly = 0o600
	if os.WriteFile(path, []byte(text), ownerOnly) != nil {
		return saveFailed
	}

	return "saved"
}
