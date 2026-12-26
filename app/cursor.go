package main

import (
	"encoding/json"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type cursorPoint struct{ X, Y float64 }

func (desktop *runtimeState) alignCursor(win application.Window, raw string) {
	var point cursorPoint
	if win == nil || desktop.window != win || json.Unmarshal([]byte(raw), &point) != nil || !point.inside() {
		return
	}

	if _, mode := desktop.tray.current(); mode != trayViewing {
		return
	}

	// 切り替え中に操作画面を閉じたり別のアプリへ移った場合は追いかけない。
	application.InvokeAsync(func() {
		if win.IsFocused() {
			point.move(win)
		}
	})
}

func (point cursorPoint) inside() bool {
	return point.X > 0 && point.X < 1 && point.Y > 0 && point.Y < 1
}
