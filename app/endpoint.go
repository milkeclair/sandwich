package main

import (
	"encoding/json"
	"runtime"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func browser(app *application.App, win application.Window) func(string) error {
	open := app.Browser.OpenURL
	if runtime.GOOS == "android" {
		open = func(url string) error {
			data, _ := json.Marshal(url)
			win.ExecJS("window.sandwichAndroid.postMessage('login:'+" + string(data) + ")")

			return nil
		}
	}

	return open
}

func (state *runtimeState) configure(win application.Window, msg string) {
	raw, ok := strings.CutPrefix(msg, state.setup)
	if !ok {
		return
	}

	next := signaling.Address(raw)
	if next == "" || save(state.file, next) != nil {
		win.ExecJS("document.querySelector('[role=alert]').textContent='HTTPSのホスト名と設定の保存先を確認してください。'")

		return
	}

	state.useEndpoint(next)
	state.host.Listen()
	state.openWindow()

	if state.removeHook != nil {
		state.removeHook()
		state.removeHook = nil
	}

	win.Close()
}

func (state *runtimeState) useEndpoint(next string) {
	state.closePanel()
	state.origin = next
	state.host.Configure(state.file, next, state.tray.startup, state.tray.share)
	state.bindDesktop()
}

func (state *runtimeState) changeEndpoint(raw string) bool {
	next := signaling.Address(raw)
	if next == "" || state.host.Busy() {
		return false
	}

	if next == state.origin {
		return true
	}

	if save(state.file, next) != nil {
		return false
	}

	state.useEndpoint(next)

	return true
}

func (state *runtimeState) endpointMessage(msg string, win application.Window) bool {
	raw, edit := strings.CutPrefix(msg, "sandwich:endpoint:")
	if !edit && msg != "sandwich:endpoint" {
		return false
	}

	result := "null"
	if edit {
		result = "false"
		if runtime.GOOS != "android" && state.changeEndpoint(raw) {
			result = "true"
		}
	}

	value, _ := json.Marshal(state.origin)
	win.ExecJS("window.endpointReply?.(" + string(value) + "," + result + ")")

	return true
}
