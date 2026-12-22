package main

import (
	_ "embed"
	"os"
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

func (state *runtimeState) prepareListening() {
	// 更新後は画面が起動を通知してから、更新前の受付状態に戻す。
	if runtime.GOOS != "android" && os.Getenv("SANDWICH_RESTART") != "1" && !state.stopped() {
		state.signals.Listen()
	}
}

func (state *runtimeState) openWindow() {
	win := state.app.Window.NewWithOptions(windowOptions(state.token))
	if runtime.GOOS == "android" {
		return
	}
	state.tray.display = attachTray(state.app, win, func() {
		if local := state.tray.current(); local != "" {
			state.session.Disconnect(local)
		} else {
			win.ExecJS("window.stopSession?.()")
		}
	})
	state.session.Sharing = state.tray.share
	state.prepareListening()
}

func attachTray(app *application.App, win *application.WebviewWindow, disconnect func()) func(string) {
	tray := app.SystemTray.New()
	menu := app.NewMenu()
	title := menu.Add("sandwich").SetEnabled(false)
	menu.Add("ウィンドウを表示").OnClick(func(*application.Context) { showWindow(win) })
	stop := menu.Add("切断").SetEnabled(false).OnClick(func(*application.Context) { disconnect() })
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
			stop.SetLabel(stopLabel(mode))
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

func stopLabel(mode string) string {
	switch mode {
	case "starting", "listening", "offline":
		return "受信を停止"
	case "resuming":
		return "再接続を取り消す"
	default:
		return "切断"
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
	case "resuming":
		return "sandwich · 再接続中"
	case "starting", "connecting":
		return "sandwich · 接続中"
	default:
		return "sandwich"
	}
}

func (state *runtimeState) trayMessage(win application.Window, mode string) {
	state.tray.show(mode)
	if runtime.GOOS == "darwin" {
		// 非表示のWebKitではタイマーと映像受信の両方が停止することがある。
		state.pulse.set(mode == "viewing", func() { win.ExecJS("window.sandwichPulse?.()") })
	}
}
