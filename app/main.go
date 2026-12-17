package main

import (
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"net/url"
	"strings"
)

var endpoint string

func main() {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "/" || u.RawQuery != "" || u.Fragment != "" {
		log.Fatal("接続先の設定を確認してください")
	}
	gate := input.New()
	app := application.New(application.Options{
		Name:       "sandwich",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: gate.Stop,
		RawMessageHandler: func(w application.Window, msg string, origin *application.OriginInfo) {
			if origin == nil || origin.Origin != endpoint || origin.TopOrigin != endpoint || !strings.HasPrefix(msg, "sandwich:") {
				return
			}
			gate.Receive(strings.TrimPrefix(msg, "sandwich:"), func(reply string) {
				w.ExecJS("window.sandwichReply?.(" + reply + ")")
			})
		},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "sandwich", Width: 1050, Height: 780, URL: endpoint})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
