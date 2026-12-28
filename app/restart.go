//go:build !android

package main

import (
	"context"
	"strconv"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/update"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type updater struct {
	cancel context.CancelFunc
	answer chan string
}

func (u *updater) stop() {
	if u.cancel != nil {
		u.cancel()
	}
}

// handleUpdate は runtimeState のロック下で呼び出す。
func (desktop *runtimeState) handleUpdate(msg string, win application.Window) bool {
	updates := &desktop.updates

	switch msg {
	case "sandwich:ready":
		desktop.ready(win)
	case "sandwich:check":
		updates.stop()
		ctx, cancel := context.WithCancel(context.Background())
		updates.cancel = cancel
		updates.answer = make(chan string, 1)
		feed := update.Configured()
		job := updateCheck{feed: feed, win: win, app: desktop.app, answer: updates.answer}
		go job.run(ctx)
	case "sandwich:apply", "sandwich:resume", "sandwich:later":
		select {
		case updates.answer <- msg:
		default:
		}
	default:
		return false
	}

	return true
}

func scheduleUpdate(win application.Window, restarted bool) {
	feed := update.Configured()
	if feed.Enabled() {
		if restarted {
			win.ExecJS("window.scheduleUpdate?.(true)")
		} else {
			win.ExecJS("window.scheduleUpdate?.(false)")
		}
	}
}

type updateCheck struct {
	feed   update.Feed
	win    application.Window
	app    *application.App
	answer <-chan string
}

func (job updateCheck) run(ctx context.Context) {
	started, err := job.feed.Start(ctx, func() (bool, bool) {
		job.win.ExecJS("window.prepareUpdate?.()")

		select {
		case action := <-job.answer:
			return action != "sandwich:later", action == "sandwich:resume"
		case <-ctx.Done():
			return false, false
		case <-time.After(time.Minute):
			return false, false
		}
	})
	if started {
		job.app.Quit()

		return
	}

	if ctx.Err() != nil {
		return
	}

	if err != nil {
		job.win.ExecJS("window.finishUpdate?.(" + strconv.Quote(update.Failure(err)) + ")")

		return
	}

	job.win.ExecJS("window.finishUpdate?.()")
}

func (desktop *runtimeState) ready(win application.Window) {
	restarted, resume := update.Ready()

	scheduleUpdate(win, restarted)

	if restarted && desktop.managesWorker() {
		if resume {
			desktop.resumeCloud = func() { desktop.resumeReceiver(win) }
		}

		desktop.probeWorker(win, restarted)

		return
	}

	desktop.checkWorker(win)

	if (!restarted || resume) && !desktop.host.Stopped() {
		if resume {
			desktop.host.Listen()
		}

		desktop.attachReceiver(win)
	}
}

func (desktop *runtimeState) resumeReceiver(win application.Window) {
	if win == desktop.window && desktop.host.Session != nil && !desktop.host.Stopped() && !desktop.host.Busy() {
		desktop.host.Listen()
		desktop.attachReceiver(win)
	}
}
