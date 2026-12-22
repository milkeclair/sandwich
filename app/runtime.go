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

func (state *runtimeState) shutdown() {
	state.lock.Lock()
	defer state.lock.Unlock()
	state.updates.stop()
	state.pulse.stop()
	state.closePanel()
	state.viewer.Close()
	state.host.Close()
}

func (state *runtimeState) receive(win application.Window, msg string, origin *application.OriginInfo) {
	state.lock.Lock()
	defer state.lock.Unlock()

	if state.origin == "" {
		state.configure(win, msg)

		return
	}

	if state.host.Session == nil || !allowed(origin, runtime.GOOS, state.token, msg) {
		return
	}

	if state.token != "" {
		msg = "sandwich:" + strings.TrimPrefix(msg, "sandwich:"+state.token+":")
	}

	if state.listeningMessage(msg, win) || state.endpointMessage(msg, win) || state.handleUpdate(msg, win) {
		return
	}

	if state.viewerMessage(win, msg) {
		return
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:signal:"); ok {
		state.host.Signals.Handle(raw, browser(state.app, win), func(data string) { win.ExecJS("window.signalReply?.(" + data + ")") })

		return
	}

	if state.token != "" && state.handleOutput(win, msg) {
		return
	}

	if msg == "sandwich:logout" {
		state.closePanel()
		// 端末鍵で受付を再開できるので、ログイン情報の削除だけでは停止が続かない。
		saved := state.host.SetPaused(true) == nil
		success := state.host.Signals.Logout() == nil
		win.ExecJS("window.logoutReply?.(" + strconv.FormatBool(success) + "," + strconv.FormatBool(saved) + ")")

		return
	}

	if msg == "sandwich:releases" {
		if err := state.app.Browser.OpenURL(releases); err != nil {
			win.ExecJS("document.getElementById('status').textContent='標準ブラウザを開けません。'")
		}

		return
	}

	if mode, ok := strings.CutPrefix(msg, "sandwich:tray:"); ok && runtime.GOOS != "android" {
		state.trayMessage(win, mode)

		return
	}

	if msg == "sandwich:minimise" {
		win.Minimise()

		return
	}

	if state.deviceMessage(win, msg) {
		return
	}

	var start func(string) bool
	if runtime.GOOS == "android" {
		start = state.host.Devices.StartHost
	}

	state.host.Session.Receive(strings.TrimPrefix(msg, "sandwich:"), start, func(reply string) {
		win.ExecJS("window.sandwichReply?.(" + reply + ")")
	})
}

func (state *runtimeState) deviceMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:recovery:"); ok {
		if (runtime.GOOS == "windows" || runtime.GOOS == "linux") && state.window != nil && state.window == win {
			local := state.host.Stopped() && !state.host.Busy() && input.CanGrant()
			data := state.host.Devices.Grants(raw, local)
			win.ExecJS("window.deviceReply?.(" + data + ")")
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:devices:"); ok {
		data, local := state.host.Devices.Handle(raw, state.host.Session.Busy())
		win.ExecJS("window.deviceReply?.(" + data + ")")

		if local != "" {
			state.host.Signals.Begin(local)
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:directory:"); ok {
		devices, busy, claim := state.host.Devices, state.host.Session.Busy(), state.host.Signals.ClaimEnrollment
		go func() { win.ExecJS("window.deviceReply?.(" + devices.Directory(raw, busy, claim) + ")") }()

		return true
	}

	return false
}

// 呼び出し側でstate.lockを保持する。
func (state *runtimeState) closePanel() {
	if state.panel != nil {
		state.panel.Close()
		state.panel = nil
	}
}

func (state *runtimeState) viewerMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:desktop:"); ok {
		if state.panel == nil || state.window == nil || state.window != win {
			return true
		}

		if reply, login := strings.CutPrefix(raw, "login:"); login {
			state.panel.Login(reply)
		} else {
			state.panel.Handle(raw)
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:viewer:"); ok && runtime.GOOS == "linux" {
		state.viewer.Handle(raw, func(data string) { win.ExecJS("window.viewerReply?.(" + data + ")") })

		return true
	}

	return false
}
