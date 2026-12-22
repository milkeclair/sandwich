package main

import (
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/application/role/viewer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type runtimeState struct {
	paused                     bool
	lock                       sync.Mutex
	tray                       trayStatus
	removeHook                 func()
	updates                    updater
	pulse                      heartbeat
	session                    host.Session
	viewer                     viewer.Session
	devices                    *wailsapi.Devices
	signals                    *signaling.Client
	app                        *application.App
	token, file, setup, origin string
}

func (state *runtimeState) shutdown() {
	state.session.Stop()
	state.lock.Lock()
	defer state.lock.Unlock()
	state.updates.stop()
	state.pulse.stop()
	state.viewer.Close()
	if state.signals != nil {
		state.signals.Close()
	}
	if state.devices != nil {
		state.devices.Close()
	}
}

func (state *runtimeState) receive(win application.Window, msg string, origin *application.OriginInfo) {
	state.lock.Lock()
	defer state.lock.Unlock()
	if state.origin == "" {
		state.configure(win, msg)
		return
	}
	if !allowed(origin, runtime.GOOS, state.token, msg) {
		return
	}
	if state.token != "" {
		msg = "sandwich:" + strings.TrimPrefix(msg, "sandwich:"+state.token+":")
	}
	if state.listeningMessage(msg, win) || state.endpointMessage(msg, win) || state.handleUpdate(msg, win) {
		return
	}
	if raw, ok := strings.CutPrefix(msg, "sandwich:viewer:"); ok && runtime.GOOS == "linux" {
		state.viewer.Handle(raw, func(data string) { win.ExecJS("window.viewerReply?.(" + data + ")") })
		return
	}
	if raw, ok := strings.CutPrefix(msg, "sandwich:signal:"); ok {
		state.signals.Handle(raw, browser(state.app, win), func(data string) { win.ExecJS("window.signalReply?.(" + data + ")") })
		return
	}
	if state.token != "" && state.handleOutput(win, msg) {
		return
	}
	if msg == "sandwich:logout" {
		// 端末鍵で受付を再開できるので、ログイン情報の削除だけでは停止が続かない。
		saved := state.setPaused(true) == nil
		success := state.signals.Logout() == nil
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
		start = state.devices.StartHost
	}
	state.session.Receive(strings.TrimPrefix(msg, "sandwich:"), start, func(reply string) {
		win.ExecJS("window.sandwichReply?.(" + reply + ")")
	})
}

func (state *runtimeState) deviceMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:devices:"); ok {
		data, local := state.devices.Handle(raw, state.session.Busy())
		win.ExecJS("window.deviceReply?.(" + data + ")")
		if local != "" {
			state.signals.Begin(local)
		}
		return true
	}
	if raw, ok := strings.CutPrefix(msg, "sandwich:directory:"); ok {
		devices, busy, claim := state.devices, state.session.Busy(), state.signals.ClaimEnrollment
		go func() { win.ExecJS("window.deviceReply?.(" + devices.Directory(raw, busy, claim) + ")") }()
		return true
	}
	return false
}
