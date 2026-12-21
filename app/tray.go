package main

import (
	_ "embed"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed build/sandwich.png
var trayIcon []byte

func showWindow(win application.Window) {
	win.UnMinimise()
	win.Show()
	win.Focus()
}

func (state *runtimeState) openWindow() {
	win := state.app.Window.NewWithOptions(windowOptions(state.token))
	if runtime.GOOS == "android" {
		return
	}
	display := attachTray(state.app, win)
	state.tray = func(mode string) {
		display(mode)
		if runtime.GOOS == "darwin" {
			// 非表示のWebKitではタイマーと映像受信の両方が停止することがある。
			state.pulse.set(mode == "viewing", func() { win.ExecJS("window.sandwichPulse?.()") })
		}
	}
}

func attachTray(app *application.App, win *application.WebviewWindow) func(string) {
	tray := app.SystemTray.New()
	menu := app.NewMenu()
	title := menu.Add("sandwich").SetEnabled(false)
	menu.Add("ウィンドウを表示").OnClick(func(*application.Context) { showWindow(win) })
	stop := menu.Add("切断").SetEnabled(false).OnClick(func(*application.Context) {
		win.ExecJS("window.stopSession?.()")
	})
	menu.AddSeparator()
	menu.Add("終了").OnClick(func(*application.Context) { app.Quit() })
	tray.SetIcon(trayIcon).SetMenu(menu)
	tray.SetTooltip("sandwich")
	if runtime.GOOS != "darwin" {
		tray.OnClick(func() { showWindow(win) })
	}
	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if trayAvailable() {
			event.Cancel()
			win.Hide()
		}
	})
	win.RegisterHook(events.Common.WindowMinimise, func(*application.WindowEvent) {
		if trayAvailable() {
			win.Hide()
		}
	})
	return func(mode string) {
		label := trayTitle(mode)
		application.InvokeAsync(func() {
			title.SetLabel(label)
			tray.SetTooltip(label)
			if mode == "listening" || mode == "offline" {
				stop.SetLabel("受信を停止")
			} else {
				stop.SetLabel("切断")
			}
			stop.SetEnabled(mode != "idle")
			if runtime.GOOS == "darwin" {
				if mode == "sharing" {
					tray.SetLabel("共有中")
				} else {
					tray.SetLabel("")
				}
			}
		})
	}
}

func trayTitle(mode string) string {
	switch mode {
	case "listening":
		return "sandwich · 受付中"
	case "request":
		return "sandwich · 接続要求あり"
	case "sharing":
		return "sandwich · 画面共有中"
	case "viewing":
		return "sandwich · 操作中"
	case "offline":
		return "sandwich · ネットワーク待ち"
	case "connecting":
		return "sandwich · 接続中"
	default:
		return "sandwich"
	}
}
