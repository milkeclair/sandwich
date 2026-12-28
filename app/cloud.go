package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed ui/worker.gz
var bundledWorker []byte

//go:embed ui/cloud.html
var cloudPage string

const (
	createCloud      = "create"
	verifyCloud      = "verify"
	cloudLimit       = 5 * time.Minute
	registrationPage = "https://dash.cloudflare.com/?to=/:account/settings/oauth-clients"
)

type cloudRequest struct {
	Action string
	Domain string
	Emails string
	Client string
}

type cloudReply struct {
	Message string  `json:"message"`
	URL     string  `json:"url,omitempty"`
	Client  *string `json:"client,omitempty"`
	Pending bool    `json:"pending"`
}

func sendCloud(win application.Window, reply cloudReply) {
	raw, err := json.Marshal(reply)
	if err == nil {
		win.ExecJS("window.cloudReply?.(" + string(raw) + ")")
	}
}

func (desktop *runtimeState) cloudMessage(win application.Window, input webMessage) bool {
	raw, ok := strings.CutPrefix(input.text, "sandwich:"+desktop.token+":cloud:")
	if !ok {
		return false
	}

	if runtime.GOOS == osAndroid || desktop.token == "" || desktop.window != win || !allowed(input, sender{platform: runtime.GOOS, token: desktop.token}) {
		return true
	}

	var request cloudRequest
	if json.Unmarshal([]byte(raw), &request) != nil {
		return true
	}

	desktop.cloudCommand(win, request)

	return true
}

func (desktop *runtimeState) cloudCommand(win application.Window, request cloudRequest) {
	if request.Action == "dismiss" {
		desktop.finishWorker()

		return
	}

	if request.Action == "revision" {
		desktop.checkWorker(win)

		return
	}

	if request.Action == "cancel" {
		if desktop.cancelCloud != nil {
			desktop.cancelCloud()
		}

		return
	}

	if desktop.cancelCloud != nil {
		sendCloud(win, cloudReply{Pending: true, Message: "処理中です。"})

		return
	}

	desktop.startCloud(win, request)
}

func (desktop *runtimeState) startCloud(win application.Window, request cloudRequest) {
	file := filepath.Join(filepath.Dir(desktop.file), "cloudflare-client")

	switch request.Action {
	case "load":
		identifier := storedClient(file)
		sendCloud(win, cloudReply{Client: &identifier})
	case "register":
		if desktop.app.Browser.OpenURL(registrationPage) != nil {
			sendCloud(win, cloudReply{Message: "Cloudflare のアカウント設定から OAuth クライアントを開いてください。"})
		}
	case createCloud, "update", verifyCloud:
		if desktop.origin != "" && desktop.host.Busy() {
			sendCloud(win, cloudReply{Message: "接続と受信を停止してから実行してください。"})

			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), cloudLimit)
		desktop.cancelCloud = cancel
		go desktop.runCloud(ctx, win, cloudJob{file: file, request: request, cancel: cancel})
	}
}

type cloudJob struct {
	file    string
	request cloudRequest
	cancel  context.CancelFunc
}

func (desktop *runtimeState) runCloud(ctx context.Context, win application.Window, job cloudJob) {
	defer job.cancel()
	report := func(reply cloudReply) {
		reply.Pending = true
		sendCloud(win, reply)
	}
	err := job.execute(ctx, browser(desktop.app, win), report)

	reply := cloudReply{Message: "構成を確認しました。", URL: "https://" + strings.ToLower(strings.TrimSpace(job.request.Domain)) + "/"}
	if err != nil {
		reply = cloudReply{Message: err.Error()}
	}

	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	desktop.cancelCloud = nil
	desktop.finishWorker()

	if win == desktop.window {
		sendCloud(win, reply)

		if reply.URL == desktop.origin && job.request.Action != verifyCloud {
			workerNotice(win, workerOffer{})
		}
	}
}

func cloudMarkup(page, token string) string {
	if token == "" {
		return page
	}

	dialog := strings.Replace(cloudPage, "CLOUD_NONCE", token, 1)

	return strings.Replace(page, "</html>", dialog+"</html>", 1)
}

func storedClient(file string) string {
	identifier, err := os.ReadFile(file)
	if err != nil || !signaling.ValidClient(string(identifier)) {
		return ""
	}

	return string(identifier)
}
