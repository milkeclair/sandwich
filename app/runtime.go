package main

import (
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/application/receiver"
	"github.com/milkeclair/sandwich/app/internal/application/role/viewer"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type desktopPanel interface {
	Login(string)
	Handle(string)
	Close()
}

type runtimeState struct {
	window                     application.Window
	panel                      desktopPanel
	lock                       sync.Mutex
	tray                       trayStatus
	removeHook                 func()
	updates                    updater
	pulse                      heartbeat
	host                       receiver.Host
	viewer                     viewer.Session
	app                        *application.App
	token, file, setup, origin string
}

func (desktop *runtimeState) shutdown() {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()
	desktop.updates.stop()
	desktop.pulse.stop()
	desktop.closePanel()
	desktop.viewer.Close()
	desktop.host.Close()
}

func (desktop *runtimeState) receive(win application.Window, msg string, origin *application.OriginInfo) {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.origin == "" {
		desktop.configure(win, msg)

		return
	}

	if desktop.host.Session == nil || !allowed(origin, runtime.GOOS, desktop.token, msg) {
		return
	}

	if desktop.token != "" {
		msg = "sandwich:" + strings.TrimPrefix(msg, "sandwich:"+desktop.token+":")
	}

	if desktop.listeningMessage(msg, win) || desktop.endpointMessage(msg, win) || desktop.handleUpdate(msg, win) {
		return
	}

	if desktop.viewerMessage(win, msg) {
		return
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:signal:"); ok {
		desktop.host.Signals.Handle(raw, browser(desktop.app, win), func(payload string) { win.ExecJS("window.signalReply?.(" + payload + ")") })

		return
	}

	if desktop.token != "" && desktop.handleOutput(win, msg) {
		return
	}

	if msg == "sandwich:logout" {
		desktop.closePanel()
		// 端末鍵で受付を再開できるので、ログイン情報の削除だけでは停止が続かない。
		saved := desktop.host.SetPaused(true) == nil
		success := desktop.host.Signals.Logout() == nil
		win.ExecJS("window.logoutReply?.(" + strconv.FormatBool(success) + "," + strconv.FormatBool(saved) + ")")

		return
	}

	if msg == "sandwich:releases" {
		if err := desktop.app.Browser.OpenURL(releases); err != nil {
			win.ExecJS("document.getElementById('status').textContent='標準ブラウザを開けません。'")
		}

		return
	}

	if mode, ok := strings.CutPrefix(msg, "sandwich:tray:"); ok && runtime.GOOS != osAndroid {
		desktop.trayMessage(win, mode)

		return
	}

	if msg == "sandwich:minimise" {
		win.Minimise()

		return
	}

	if desktop.deviceMessage(win, msg) {
		return
	}

	var start func(string) bool
	if runtime.GOOS == osAndroid {
		start = desktop.host.Devices.StartHost
	}

	desktop.host.Session.Receive(strings.TrimPrefix(msg, "sandwich:"), start, func(reply string) {
		win.ExecJS("window.sandwichReply?.(" + reply + ")")
	})
}

func (desktop *runtimeState) deviceMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:recovery:"); ok {
		if (runtime.GOOS == "windows" || runtime.GOOS == osLinux) && desktop.window != nil && desktop.window == win {
			local := desktop.host.Stopped() && !desktop.host.Busy() && input.CanGrant()
			payload := desktop.host.Devices.Grants(raw, local)
			win.ExecJS("window.deviceReply?.(" + payload + ")")
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:devices:"); ok {
		payload, local := desktop.host.Devices.Handle(raw, desktop.host.Session.Busy())
		win.ExecJS("window.deviceReply?.(" + payload + ")")

		if local != "" {
			desktop.host.Signals.Begin(local)
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:directory:"); ok {
		devices, busy, claim := desktop.host.Devices, desktop.host.Session.Busy(), desktop.host.Signals.ClaimEnrollment
		go func() { win.ExecJS("window.deviceReply?.(" + devices.Directory(raw, busy, claim) + ")") }()

		return true
	}

	return false
}

// 呼び出し側でstate.lockを保持する。
func (desktop *runtimeState) closePanel() {
	if desktop.panel != nil {
		desktop.panel.Close()
		desktop.panel = nil
	}
}

func (desktop *runtimeState) viewerMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:desktop:"); ok {
		if desktop.panel == nil || desktop.window == nil || desktop.window != win {
			return true
		}

		if reply, login := strings.CutPrefix(raw, "login:"); login {
			desktop.panel.Login(reply)
		} else {
			desktop.panel.Handle(raw)
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:viewer:"); ok && runtime.GOOS == osLinux {
		desktop.viewer.Handle(raw, func(payload string) { win.ExecJS("window.viewerReply?.(" + payload + ")") })

		return true
	}

	return false
}
