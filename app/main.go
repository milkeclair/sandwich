package main

import (
	_ "embed"
	"encoding/json"
	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"net/url"
	"runtime"
	"strings"
)

var endpoint string

//go:embed ui/screen.html
var screen string

//go:embed ui/screen.js
var script string

func windowOptions(url string) application.WebviewWindowOptions {
	target, _ := json.Marshal(url)
	markup, _ := json.Marshal(screen)
	options := application.WebviewWindowOptions{
		Title: "sandwich", Width: 1050, Height: 780, URL: url,
		JS: "(()=>{\n" + script + "\nmount(" + string(target) + "," + string(markup) + ")})()",
	}
	// Windows版WailsはHTML指定時だけWebView2に初期スクリプトを登録する。
	if runtime.GOOS == "windows" {
		options.HTML = "<!doctype html><script>location.replace(" + string(target) + ")</script>"
	}
	return options
}

func main() {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "/" || u.RawQuery != "" || u.Fragment != "" {
		log.Fatal("接続先の設定を確認してください")
	}
	var session host.Session
	app := application.New(application.Options{
		Name:       "sandwich",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: session.Stop,
		RawMessageHandler: func(w application.Window, msg string, origin *application.OriginInfo) {
			if origin == nil || origin.Origin != endpoint || origin.TopOrigin != endpoint || !strings.HasPrefix(msg, "sandwich:") {
				return
			}
			session.Receive(strings.TrimPrefix(msg, "sandwich:"), func(reply string) {
				w.ExecJS("window.sandwichReply?.(" + reply + ")")
			})
		},
	})
	app.Window.NewWithOptions(windowOptions(endpoint))
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
