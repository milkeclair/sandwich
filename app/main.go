package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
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

func windowOptions(token string) application.WebviewWindowOptions {
	markup := strings.Replace(screen, "<style>", "<style>"+styles, 1)
	init := "<script>" + script + ";sandwichUI.local('" + token + "')</script>"
	return application.WebviewWindowOptions{Title: "sandwich", Width: 1050, Height: 780, HTML: strings.Replace(markup, "</html>", init+"</html>", 1)}
}

// 送信元URLを取得できないWebViewでも、同梱HTMLにだけ渡した値を照合する。
func allowed(origin *application.OriginInfo, os, token, msg string) bool {
	if os == "android" {
		return strings.HasPrefix(msg, "sandwich:")
	}
	if token == "" || !strings.HasPrefix(msg, "sandwich:"+token+":") {
		return false
	}
	if origin != nil {
		if origin.TopOrigin != "" && origin.TopOrigin != origin.Origin {
			return false
		}
		if os == "darwin" && !origin.IsMainFrame {
			return false
		}
		if strings.HasPrefix(origin.Origin, "https:") || strings.HasPrefix(origin.Origin, "http:") {
			return false
		}
	}
	return os == "windows" || os == "darwin" || os == "linux"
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
	var session host.Session
	var signals *signaling.Client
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
			if signals != nil {
				signals.Close()
			}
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
				signals = signaling.New(endpoint)
				app.Window.NewWithOptions(windowOptions(token))
				w.Close()
				return
			}
			if !allowed(origin, runtime.GOOS, token, msg) {
				return
			}
			if token != "" {
				msg = "sandwich:" + strings.TrimPrefix(msg, "sandwich:"+token+":")
			}
			if raw, ok := strings.CutPrefix(msg, "sandwich:signal:"); ok {
				open := app.Browser.OpenURL
				if runtime.GOOS == "android" {
					open = func(url string) error {
						data, _ := json.Marshal(url)
						w.ExecJS("window.sandwichAndroid.postMessage('login:'+" + string(data) + ")")
						return nil
					}
				}
				signals.Handle(raw, open, func(data string) { w.ExecJS("window.signalReply?.(" + data + ")") })
				return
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
		signals = signaling.New(endpoint)
		app.Window.NewWithOptions(windowOptions(token))
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
