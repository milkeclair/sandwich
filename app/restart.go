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

// handle は runtimeState のロック下で呼び出す。
func (u *updater) handle(msg string, win application.Window, app *application.App) bool {
	switch msg {
	case "sandwich:ready":
		restarted, resume := update.Ready()
		if update.Configured().URL != "" {
			if resume {
				win.ExecJS("window.scheduleUpdate?.(true)")
			} else if restarted {
				win.ExecJS("window.scheduleUpdate?.(false,true)")
			} else {
				win.ExecJS("window.scheduleUpdate?.(false)")
			}
		}
	case "sandwich:check":
		u.stop()
		ctx, cancel := context.WithCancel(context.Background())
		u.cancel = cancel
		u.answer = make(chan string, 1)
		go check(ctx, win, app, u.answer)
	case "sandwich:apply", "sandwich:resume", "sandwich:later":
		select {
		case u.answer <- msg:
		default:
		}
	default:
		return false
	}
	return true
}

func check(ctx context.Context, win application.Window, app *application.App, answer <-chan string) {
	started, err := update.Configured().Start(ctx, func() (bool, bool) {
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
