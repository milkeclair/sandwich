package main

import (
	"context"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func workerNotice(win application.Window, origin, current, next string) {
	win.ExecJS("window.workerReply?.(" + strconv.Quote(origin) + "," + strconv.Quote(current) + "," + strconv.Quote(next) + ")")
}

func (desktop *runtimeState) checkWorker(win application.Window) {
	origin := desktop.origin
	if runtime.GOOS == osAndroid || origin == "" || desktop.cancelCloud != nil || storedClient(filepath.Join(filepath.Dir(desktop.file), "cloudflare-client")) == "" {
		return
	}

	go func() {
		worker, err := workerModule()
		if err != nil {
			return
		}

		current := worker.Available(context.Background(), origin)
		desktop.lock.Lock()
		defer desktop.lock.Unlock()

		if desktop.window != win || desktop.origin != origin || desktop.cancelCloud != nil {
			return
		}

		if current != "" {
			workerNotice(win, origin, current, worker.Build)
		} else {
			workerNotice(win, "", "", "")
		}
	}()
}
