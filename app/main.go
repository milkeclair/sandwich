package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var endpoint string

//go:embed ui/screen.html
var screen string

//go:embed ui/screen.css
var styles string

//go:embed ui/screen.js
var script string

func windowOptions(url, token string) application.WebviewWindowOptions {
	nonce, _ := json.Marshal(token)
	target, _ := json.Marshal(url)
	markup, _ := json.Marshal(strings.Replace(screen, "<style>", "<style>"+styles, 1))
	options := application.WebviewWindowOptions{
		Title: "sandwich", Width: 1050, Height: 780, URL: url,
		JS: "(()=>{\n" + script + "\nsandwichUI.mount(" + string(target) + "," + string(markup) + "," + string(nonce) + ")})()",
	}
	// Windows版WailsはHTML指定時だけWebView2に初期スクリプトを登録する。
	if runtime.GOOS == "windows" {
		options.HTML = "<!doctype html><script>location.replace(" + string(target) + ")</script>"
	}
	return options
}

func trusted(origin *application.OriginInfo, target, os string) bool {
	if origin == nil || origin.Origin != target {
		return false
	}
	// WKWebView は TopOrigin を渡さず、送信元フレームを明示する。
	if os == "darwin" {
		return origin.IsMainFrame
	}
	return os == "windows" && origin.TopOrigin == target
}

func allowed(origin *application.OriginInfo, target, os, token, msg string) bool {
	// Android は WebMessageListener で送信元とメインフレームを検証してから JNI に渡す。
	if os == "android" {
		return strings.HasPrefix(msg, "sandwich:")
	}
	// WebKitGTK は子フレームの送信にもトップのURLを返すため、URLだけでは判別できない。
	if os == "linux" {
		return origin != nil && origin.Origin == target && token != "" && strings.HasPrefix(msg, "sandwich:"+token+":")
	}
	return trusted(origin, target, os) && strings.HasPrefix(msg, "sandwich:")
}

func main() {
	token := ""
	if runtime.GOOS == "linux" {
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
	var session host.Session
	var devices *wailsapi.Devices
	var app *application.App
	var mu sync.Mutex
	setup := "setup:" + rand.Text() + ":"
	app = application.New(application.Options{
		Name: "sandwich",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() {
			session.Stop()
			mu.Lock()
			defer mu.Unlock()
			if devices != nil {
				devices.Close()
			}
		},
		RawMessageHandler: func(w application.Window, msg string, origin *application.OriginInfo) {
			mu.Lock()
			defer mu.Unlock()
			if endpoint == "" {
				raw, ok := strings.CutPrefix(msg, setup)
				if !ok {
					return
				}
				next := address(raw)
				if next == "" || save(file, next) != nil {
					w.ExecJS("document.querySelector('[role=alert]').textContent='HTTPSのホスト名と設定の保存先を確認してください。'")
					return
				}
				endpoint = next
				devices = wailsapi.NewDevices(endpoint)
				app.Window.NewWithOptions(windowOptions(endpoint, token))
				w.Close()
				return
			}
			if !allowed(origin, endpoint, runtime.GOOS, token, msg) {
				return
			}
			if token != "" {
				msg = "sandwich:" + strings.TrimPrefix(msg, "sandwich:"+token+":")
			}
			if msg == "sandwich:minimise" {
				w.Minimise()
				return
			}
			if raw, ok := strings.CutPrefix(msg, "sandwich:devices:"); ok {
				w.ExecJS("window.deviceReply?.(" + devices.Handle(raw, session.Busy()) + ")")
				return
			}
			session.Receive(strings.TrimPrefix(msg, "sandwich:"), func(reply string) {
				w.ExecJS("window.sandwichReply?.(" + reply + ")")
			})
		},
	})
	if endpoint == "" {
		app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "sandwich", Width: 560, Height: 440, HTML: strings.Replace(setupPage, "setup:NONCE:", setup, 1)})
	} else {
		devices = wailsapi.NewDevices(endpoint)
		app.Window.NewWithOptions(windowOptions(endpoint, token))
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
