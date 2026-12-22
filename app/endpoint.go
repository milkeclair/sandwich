package main

import (
	"encoding/json"
	"runtime"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func browser(app *application.App, win application.Window) func(string) error {
	open := app.Browser.OpenURL
	if runtime.GOOS == "android" {
		open = func(url string) error {
			data, _ := json.Marshal(url)
			win.ExecJS("window.sandwichAndroid.postMessage('login:'+" + string(data) + ")")
			return nil
		}
	}
	return open
}

func (state *runtimeState) configure(win application.Window, msg string) {
	raw, ok := strings.CutPrefix(msg, state.setup)
	if !ok {
		return
	}
	next := address(raw)
	if next == "" || save(state.file, next) != nil {
		win.ExecJS("document.querySelector('[role=alert]').textContent='HTTPSのホスト名と設定の保存先を確認してください。'")
		return
	}
	state.useEndpoint(next)
	state.openWindow()
	if state.removeHook != nil {
		state.removeHook()
		state.removeHook = nil
	}
	win.Close()
}

func (state *runtimeState) useEndpoint(next string) {
	if state.signals != nil {
		state.signals.Close()
		state.devices.Close()
	}
	state.origin = next
	state.devices = wailsapi.NewDevices(next)
	state.signals = signaling.WithVault(next, state.devices)
	signals, devices := state.signals, state.devices
	state.session.Offer = func(local, sdp string) bool {
		signature, err := devices.SignOffer(local, sdp)
		return err == nil && signals.SendOffer(local, sdp, signature)
	}
	state.session.Restore = devices.Restore
	state.session.Register = devices.RegisterViewer
	state.session.Displayed = devices.Displayed
	if runtime.GOOS != "android" {
		signals.CanApprove = input.CanApprove
		signals.CanShare = input.CanApprove
		signals.Start = func(local string, reply func(string)) {
			state.session.Begin(local, devices.StartHost, reply)
		}
	}
	signals.CancelPending = state.session.CancelPending
	state.signals.Answer = state.session.Answer
	state.signals.Inspect = state.devices.Inspect
	signals.Reveal = devices.Reveal
	state.signals.SignHost = state.devices.SignHost
	state.signals.Receiver = state.devices.Receiver
	state.signals.SetPaused(state.stopped())
	state.signals.Registration = state.session.Renew
	state.signals.ViewerRevoked = state.session.ViewerRevoked
}

func (state *runtimeState) busy() bool {
	return state.session.Busy() || state.signals.Busy()
}

func (state *runtimeState) changeEndpoint(raw string) bool {
	next := address(raw)
	if next == "" || state.busy() {
		return false
	}
	if next == state.origin {
		return true
	}
	if save(state.file, next) != nil {
		return false
	}
	state.useEndpoint(next)
	return true
}

func (state *runtimeState) endpointMessage(msg string, win application.Window) bool {
	raw, edit := strings.CutPrefix(msg, "sandwich:endpoint:")
	if !edit && msg != "sandwich:endpoint" {
		return false
	}
	result := "null"
	if edit {
		result = "false"
		if runtime.GOOS != "android" && state.changeEndpoint(raw) {
			result = "true"
		}
	}
	value, _ := json.Marshal(state.origin)
	win.ExecJS("window.endpointReply?.(" + string(value) + "," + result + ")")
	return true
}
