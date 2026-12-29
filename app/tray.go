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
	showDock()
	win.UnMinimise()
	win.Show()
	win.Focus()
}

func (desktop *runtimeState) openWindow() {
	win := desktop.app.Window.NewWithOptions(windowOptions(desktop.token))

	desktop.window = win
	if runtime.GOOS != osAndroid {
		desktop.tray.attach(desktop.attachTray(win))
	}
}

func (desktop *runtimeState) attachTray(win *application.WebviewWindow) func(string) {
	app := desktop.app
	tray := app.SystemTray.New()
	menu := app.NewMenu()
	title := menu.Add(appName).SetEnabled(false)
	menu.Add("ウィンドウを表示").OnClick(func(*application.Context) { showWindow(win) })
	stop := menu.Add("切断").SetEnabled(false).OnClick(func(*application.Context) { desktop.stopTray(win) })
	menu.AddSeparator()
	menu.Add("終了").OnClick(func(*application.Context) { app.Quit() })
	tray.SetIcon(trayIcon).SetMenu(menu)
	tray.SetTooltip(appName)

	if runtime.GOOS != osDarwin {
		tray.OnClick(func() { showWindow(win) })
	}

	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if trayAvailable() {
			event.Cancel()
			win.Hide()
			hideDock()
		}
	})
	win.RegisterHook(events.Common.WindowMinimise, func(*application.WindowEvent) {
		if trayAvailable() {
			win.Hide()
			hideDock()
		}
	})

	return func(mode string) {
		label := trayTitle(mode)
		application.InvokeAsync(func() {
			title.SetLabel(label)
			tray.SetTooltip(label)
			stop.SetLabel(stopLabel(mode))
			stop.SetEnabled(mode != trayIdle)

			if runtime.GOOS == osDarwin {
				if mode == traySharing {
					tray.SetLabel("共有中")
				} else {
					tray.SetLabel("")
				}
			}
		})
	}
}

func receiving(mode string) bool {
	return mode == "starting" || mode == "listening" || mode == "offline"
}

func stopLabel(mode string) string {
	if receiving(mode) {
		return "受信を停止"
	}

	switch mode {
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
	case traySharing:
		return "sandwich · 画面共有中"
	case trayViewing:
		return "sandwich · 操作中"
	case "offline":
		return "sandwich · ネットワーク待ち"
	case "resuming":
		return "sandwich · 再接続中"
	case "starting", "connecting":
		return "sandwich · 接続中"
	default:
		return appName
	}
}

func (desktop *runtimeState) trayMessage(win application.Window, mode string) {
	if receiving(mode) && desktop.host.Stopped() {
		return
	}

	desktop.tray.show(mode)

	if runtime.GOOS == osDarwin {
		// 非表示のWebKitではタイマーと映像受信の両方が停止することがある。
		if win != nil && win == desktop.window {
			monitorViewer(win, mode)
		}

		if mode == trayViewing {
			desktop.pulse.start(func() { win.ExecJS("window.sandwichPulse?.()") })
		} else {
			desktop.pulse.stop()
		}
	}
}

func (desktop *runtimeState) stopTray(win application.Window) {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.host.Session == nil {
		return
	}

	local, mode := desktop.tray.current()
	if local != "" {
		desktop.host.Session.Disconnect(local)

		return
	}

	if !receiving(mode) {
		if mode != trayIdle {
			win.ExecJS("window.stopSession?.()")
		}

		return
	}

	desktop.cancelAdministrativeSetup()
	err := desktop.host.SetPaused(true)
	desktop.tray.show(trayIdle)
	win.ExecJS("window.listeningStopped?.()")

	if err != nil {
		win.ExecJS("window.listeningError?.(true)")
	}
}
