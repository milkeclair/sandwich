//go:build !android

package main

import (
	"context"
	"log"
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
func (state *runtimeState) handleUpdate(msg string, win application.Window) bool {
	updates := &state.updates
	switch msg {
	case "sandwich:ready":
		restarted, resume := update.Ready()
		feed := update.Configured()
		if resume && !state.host.Stopped() {
			state.host.Listen()
			if feed.URL == "" {
				win.ExecJS("window.startListening?.()")
			} else {
				win.ExecJS("window.scheduleUpdate?.(true)")
			}
			return true
		}
		if feed.URL != "" {
			if restarted {
				win.ExecJS("window.scheduleUpdate?.(false,true)")
			} else if feed.RequiresAccess() {
				win.ExecJS("window.scheduleUpdate?.(false,false,true)")
			} else {
				win.ExecJS("window.scheduleUpdate?.(false)")
			}
		}
		if !restarted && !state.host.Stopped() {
			win.ExecJS("window.startListening?.()")
		}
	case "sandwich:check":
		updates.stop()
		ctx, cancel := context.WithCancel(context.Background())
		updates.cancel = cancel
		updates.answer = make(chan string, 1)
		feed := update.Configured().WithAccess(state.origin, state.host.Devices.Cached)
		go check(ctx, feed, win, state.app, updates.answer)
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

func check(ctx context.Context, feed update.Feed, win application.Window, app *application.App, answer <-chan string) {
	started, err := feed.Start(ctx, func() (bool, bool) {
		win.ExecJS("window.prepareUpdate?.()")
		select {
		case action := <-answer:
			return action != "sandwich:later", action == "sandwich:resume"
		case <-ctx.Done():
			return false, false
		case <-time.After(time.Minute):
			return false, false
		}
	})
	if started {
		app.Quit()
		return
	}
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		log.Print("更新を見送りました。", err)
	}
	win.ExecJS("window.finishUpdate?.()")
}
