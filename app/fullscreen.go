package main

import "github.com/wailsapp/wails/v3/pkg/application"

func (desktop *runtimeState) fullscreen(win application.Window, msg string) bool {
	switch msg {
	case "sandwich:fullscreen":
		if win == desktop.window && win != nil {
			win.ToggleFullscreen()
		}
	case "sandwich:windowed":
		if win == desktop.window && win != nil && win.IsFullscreen() {
			win.UnFullscreen()
		}
	default:
		return false
	}

	return true
}
