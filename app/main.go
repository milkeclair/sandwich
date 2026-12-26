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

	return application.WebviewWindowOptions{Title: appName, Width: mainWidth, Height: mainHeight, HTML: strings.Replace(markup, "</html>", init+"</html>", 1)}
}

type webMessage struct {
	origin *application.OriginInfo
	text   string
}

type sender struct {
	platform string
	token    string
}

// 送信元URLを取得できないWebViewでも、同梱HTMLにだけ渡した値を照合する。
func allowed(input webMessage, source sender) bool {
	origin, msg := input.origin, input.text
	platform, token := source.platform, source.token

	if platform == osAndroid {
		return strings.HasPrefix(msg, "sandwich:")
	}

	if token == "" || !strings.HasPrefix(msg, "sandwich:"+token+":") {
		return false
	}

	if origin != nil {
		if origin.TopOrigin != "" && origin.TopOrigin != origin.Origin {
			return false
		}

		if platform == osDarwin && !origin.IsMainFrame {
			return false
		}

		if strings.HasPrefix(origin.Origin, "https:") || strings.HasPrefix(origin.Origin, "http:") {
			return false
		}
	}

	return platform == "windows" || platform == osDarwin || platform == osLinux
}

func main() {
	if slices.Contains(os.Args, "--check-seat") {
		if err := seatCommand(os.Args, "--check-seat", standby.CheckSeat); err != nil {
			log.Fatal("ログイン画面と登録サービスの対応を確認できませんでした。")
		}

		return
	}

	if slices.Contains(os.Args, "--recovery-seat") {
		if err := seatCommand(os.Args, "--recovery-seat", standby.RunSeat); err != nil {
			log.Fatal("ログイン画面の復旧を準備または継続できませんでした。")
		}

		return
	}

	token := ""
	if runtime.GOOS != osAndroid {
		token = rand.Text()
	}

	root, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}

	file := filepath.Join(root, appName, "endpoint")
	if slices.Contains(os.Args, "--standby") {
		if err := runStandby(startup{args: os.Args, file: file}, standby.Run); err != nil {
			log.Fatal("復旧の受付を開始または継続できませんでした。")
		}

		return
	}

	desktop := &runtimeState{token: token, file: file, setup: "setup:" + rand.Text() + ":"}
	if !desktop.launch(os.Args, endpoint) {
		return
	}

	desktop.run()
}

func (desktop *runtimeState) run() {
	app := application.New(application.Options{
		Name:       appName,
		Mac:        application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		OnShutdown: desktop.shutdown,
		RawMessageHandler: func(win application.Window, msg string, origin *application.OriginInfo) {
			desktop.receive(win, webMessage{text: msg, origin: origin})
		},
	})

	desktop.app = app
	if desktop.origin == "" {
		setup := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: appName, Width: setupWidth, Height: setupHeight, HTML: strings.Replace(setupPage, "setup:NONCE:", desktop.setup, 1)})
		if runtime.GOOS == osDarwin {
			desktop.removeHook = setup.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) { app.Quit() })
		}
	} else {
		if runtime.GOOS == osAndroid {
			mobile.Store(desktop)
		}

		desktop.openWindow()
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
