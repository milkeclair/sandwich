package main

import (
	"context"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/application/update"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// 呼び出し時はdesktop.lockの内側。OSの鍵の確認や通信中は接続操作を妨げない。
func (desktop *runtimeState) inspectUpdate(win application.Window) {
	devices := desktop.host.Devices
	feed := update.Configured().WithAccess(desktop.origin, devices.Saved)
	go func() {
		result := feed.Inspect(context.Background())
		desktop.lock.Lock()
		defer desktop.lock.Unlock()

		if desktop.host.Devices == nil {
			return
		}

		if desktop.host.Devices != devices {
			result = update.Inspection{State: "origin"}
		}

		payload, err := json.Marshal(result)
		if err == nil {
			win.ExecJS("window.updateReply?.(" + string(payload) + ")")
		}
	}()
}

func (desktop *runtimeState) releaseMessage(win application.Window, msg string) bool {
	switch msg {
	case "sandwich:inspect":
		desktop.inspectUpdate(win)
	case "sandwich:releases":
		if err := desktop.app.Browser.OpenURL(releases); err != nil {
			win.ExecJS("document.getElementById('status').textContent='標準ブラウザを開けません。'")
		}
	default:
		return false
	}

	return true
}
