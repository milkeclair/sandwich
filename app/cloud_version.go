package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type workerOffer struct {
	Origin  string `json:"origin"`
	Current string `json:"current"`
	Next    string `json:"next"`
	Joint   bool   `json:"joint"`
}

func workerNotice(win application.Window, offer workerOffer) {
	payload, err := json.Marshal(offer)
	if err == nil {
		win.ExecJS("window.workerReply?.(" + string(payload) + ")")
	}
}

func (desktop *runtimeState) managesWorker() bool {
	return runtime.GOOS != osAndroid && desktop.origin != "" && storedClient(filepath.Join(filepath.Dir(desktop.file), "cloudflare-client")) != ""
}

func (desktop *runtimeState) checkWorker(win application.Window) {
	if desktop.managesWorker() && desktop.cancelCloud == nil {
		const notifyOnly = false
		desktop.probeWorker(win, notifyOnly)
	}
}

func (desktop *runtimeState) finishWorker() {
	if desktop.cancelCloud == nil && desktop.resumeCloud != nil {
		resume := desktop.resumeCloud
		desktop.resumeCloud = nil
		resume()
	}
}

func (desktop *runtimeState) resumeReceiver(win application.Window) {
	if win == desktop.window && desktop.host.Session != nil && !desktop.host.Stopped() && !desktop.host.Busy() {
		desktop.host.Listen()
		desktop.attachReceiver(win)
	}
}

func (desktop *runtimeState) probeWorker(win application.Window, joint bool) {
	origin := desktop.origin
	go func() {
		worker, err := workerModule()

		var current string
		if err == nil {
			current = worker.Available(context.Background(), origin)
		}

		desktop.lock.Lock()
		defer desktop.lock.Unlock()

		if desktop.window != win || desktop.origin != origin || desktop.cancelCloud != nil {
			return
		}

		if current == "" {
			desktop.finishWorker()
			workerNotice(win, workerOffer{})

			return
		}

		workerNotice(win, workerOffer{Origin: origin, Current: current, Next: worker.Build, Joint: joint && !desktop.host.Busy()})
	}()
}
