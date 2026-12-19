// Package main は sandwich の操作画面を起動します。
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/application/role/viewer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

var (
	endpoint string
	mobile   atomic.Pointer[runtimeState]
	releases = "https://github.com/milkeclair/sandwich/releases"
)

//go:embed ui/screen.html
var screen string

//go:embed ui/screen.css
var styles string

//go:embed ui/screen.js
var script string

const (
	mainWidth   = 1050
	mainHeight  = 780
	setupWidth  = 560
	setupHeight = 440
)

func windowOptions(token string) application.WebviewWindowOptions {
	markup := strings.Replace(screen, "<style>", "<style>"+styles, 1)
	init := "<script>" + script + ";sandwichUI.local('" + token + "','" + runtime.GOOS + "')</script>"
	return application.WebviewWindowOptions{Title: "sandwich", Width: mainWidth, Height: mainHeight, HTML: strings.Replace(markup, "</html>", init+"</html>", 1)}
}

// 送信元URLを取得できないWebViewでも、同梱HTMLにだけ渡した値を照合する。
func allowed(origin *application.OriginInfo, platform, token, msg string) bool {
	if platform == "android" {
		return strings.HasPrefix(msg, "sandwich:")
	}
	if token == "" || !strings.HasPrefix(msg, "sandwich:"+token+":") {
		return false
	}
	if origin != nil {
		if origin.TopOrigin != "" && origin.TopOrigin != origin.Origin {
			return false
		}
		if platform == "darwin" && !origin.IsMainFrame {
			return false
		}
		if strings.HasPrefix(origin.Origin, "https:") || strings.HasPrefix(origin.Origin, "http:") {
			return false
		}
	}
	return platform == "windows" || platform == "darwin" || platform == "linux"
}

func main() {
	token := ""
	if runtime.GOOS != "android" {
		token = rand.Text()
	}
	root, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(root, "sandwich", "endpoint")
	if runtime.GOOS != "android" {
		endpoint = configured(file, endpoint)
	}
	state := &runtimeState{token: token, file: file, setup: "setup:" + rand.Text() + ":"}
	app := application.New(application.Options{
		Name:              "sandwich",
		Mac:               application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		OnShutdown:        state.shutdown,
		RawMessageHandler: state.receive,
	})
	state.app = app
	if endpoint == "" {
		setup := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "sandwich", Width: setupWidth, Height: setupHeight, HTML: strings.Replace(setupPage, "setup:NONCE:", state.setup, 1)})
		if runtime.GOOS == "darwin" {
			state.removeHook = setup.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) { app.Quit() })
		}
	} else {
		state.useEndpoint(endpoint)
		if runtime.GOOS == "android" {
			mobile.Store(state)
		}
		state.openWindow()
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

type runtimeState struct {
	lock                       sync.Mutex
	tray                       func(string)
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
	if state.endpointMessage(msg, win) || state.handleUpdate(msg, win) {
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
	if text, ok := strings.CutPrefix(msg, "sandwich:save:"); ok && state.token != "" {
		// 保存先を選んでいる間も、接続と切断のメッセージを処理する。
		go state.saveLog(win, text)
		return
	}
	if raw, ok := strings.CutPrefix(msg, "sandwich:copy:"); ok && state.token != "" {
		if reply := copyReply(raw, state.app.Clipboard.SetText); reply != "" {
			win.ExecJS(reply)
		}
		return
	}
	if msg == "sandwich:logout" {
		success := state.signals.Logout() == nil
		if success {
			win.ExecJS("window.logoutReply?.(true)")
		} else {
			win.ExecJS("window.logoutReply?.(false)")
		}
		return
	}
	if msg == "sandwich:releases" {
		if err := state.app.Browser.OpenURL(releases); err != nil {
			win.ExecJS("document.getElementById('status').textContent='標準ブラウザを開けません。'")
		}
		return
	}
	if mode, ok := strings.CutPrefix(msg, "sandwich:tray:"); ok && state.tray != nil {
		state.tray(mode)
		return
	}
	if msg == "sandwich:minimise" {
		win.Minimise()
		return
	}
	if raw, ok := strings.CutPrefix(msg, "sandwich:devices:"); ok {
		win.ExecJS("window.deviceReply?.(" + state.devices.Handle(raw, state.session.Busy()) + ")")
		return
	}
	state.session.Receive(strings.TrimPrefix(msg, "sandwich:"), func(reply string) {
		win.ExecJS("window.sandwichReply?.(" + reply + ")")
	})
}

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
