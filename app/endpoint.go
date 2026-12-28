package main

import (
	"encoding/json"
	"runtime"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/application/receiver"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func browser(app *application.App, win application.Window) func(string) error {
	open := app.Browser.OpenURL
	if runtime.GOOS == osAndroid {
		open = func(url string) error {
			encoded, _ := json.Marshal(url)
			win.ExecJS("window.sandwichAndroid.postMessage('login:'+" + string(encoded) + ")")

			return nil
		}
	}

	return open
}

func (desktop *runtimeState) configure(win application.Window, msg string) {
	raw, ok := strings.CutPrefix(msg, desktop.setup)
	if !ok {
		return
	}

	next := signaling.Address(raw)
	if desktop.cancelCloud != nil || next == "" || save(desktop.file, next) != nil {
		win.ExecJS("document.querySelector('[role=alert]').textContent='HTTPSのホスト名と設定の保存先を確認してください。'")

		return
	}

	desktop.useEndpoint(next)
	desktop.host.Listen()
	desktop.openWindow()

	if desktop.removeHook != nil {
		desktop.removeHook()
		desktop.removeHook = nil
	}

	win.Close()
}

func (desktop *runtimeState) useEndpoint(next string) {
	desktop.cancelAdministrativeSetup()
	desktop.closePanel()
	desktop.resumeCloud = nil
	desktop.origin = next
	desktop.handoffGeneration++
	config := receiver.Config{
		File: desktop.file, Origin: next, Status: desktop.tray.startup, Sharing: desktop.tray.share,
		Clipboard: desktop.clipPort(), Handoff: desktop.consoleHandoff,
	}

	if config.Handoff != nil {
		config.Sharing = desktop.handoffStatus(desktop.handoffGeneration)
	}

	desktop.host.Configure(config)
	desktop.bindDesktop()
}

func (desktop *runtimeState) changeEndpoint(raw string) bool {
	next := signaling.Address(raw)
	if desktop.cancelCloud != nil || next == "" || desktop.host.Busy() {
		return false
	}

	if next == desktop.origin {
		return true
	}

	if save(desktop.file, next) != nil {
		return false
	}

	desktop.useEndpoint(next)

	return true
}

func (desktop *runtimeState) endpointMessage(msg string, win application.Window) bool {
	raw, edit := strings.CutPrefix(msg, "sandwich:endpoint:")
	if !edit && msg != "sandwich:endpoint" {
		return false
	}

	result := "null"
	if edit {
		result = "false"
		if runtime.GOOS != osAndroid && desktop.changeEndpoint(raw) {
			result = "true"
			workerNotice(win, workerOffer{})
			desktop.checkWorker(win)
		}
	}

	value, _ := json.Marshal(desktop.origin)
	win.ExecJS("window.endpointReply?.(" + string(value) + "," + result + ")")

	return true
}
