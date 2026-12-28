package main

import (
	"context"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/application/update"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// 呼び出し時はdesktop.lockの内側。通信中は接続操作を妨げない。
func (desktop *runtimeState) inspectUpdate(win application.Window) {
	feed := update.Configured()
	go func() {
		result := feed.Inspect(context.Background())
		desktop.lock.Lock()
		defer desktop.lock.Unlock()

		if desktop.host.Devices == nil {
			return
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
		desktop.checkWorker(win)
		desktop.inspectUpdate(win)
	case "sandwich:releases":
		if err := desktop.app.Browser.OpenURL(update.Releases); err != nil {
			win.ExecJS("document.getElementById('status').textContent='標準ブラウザを開けません。'")
		}
	default:
		return false
	}

	return true
}
