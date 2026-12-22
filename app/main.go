// Package main は sandwich の操作画面を起動します。
package main

import (
	"crypto/rand"
	_ "embed"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/milkeclair/sandwich/app/internal/application/receiver/standby"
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
	if slices.Contains(os.Args, "--standby") {
		if err := runStandby(os.Args, file, standby.Run); err != nil {
			log.Fatal("復旧の受付を開始または継続できませんでした。")
		}
		return
	}
	if runtime.GOOS != "android" {
		endpoint = configured(file, endpoint)
	}
	state := &runtimeState{token: token, file: file, setup: "setup:" + rand.Text() + ":"}
	if endpoint != "" {
		state.useEndpoint(endpoint)
		state.host.Listen()
	}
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
		if runtime.GOOS == "android" {
			mobile.Store(state)
		}
		state.openWindow()
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
