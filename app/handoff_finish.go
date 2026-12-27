package main

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/session"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func (desktop *runtimeState) limitHandoffViewer(handoff *viewerHandoff) {
	handoff.timer = time.AfterFunc(session.LoginTimeout, func() { desktop.endHandoffViewer(handoff) })
}

func (desktop *runtimeState) confirmHandoffPrepared(handoff *viewerHandoff) {
	desktop.lock.Lock()
	if desktop.handoffViewer != handoff || !waitsForRecoveryEnd(handoff.transition.source) || handoff.transition.prepared {
		desktop.lock.Unlock()

		return
	}

	handoff.transition.prepared = true
	start := handoff.afterRecovery()
	desktop.lock.Unlock()

	if start != nil {
		start()
	}
}

// afterRecovery は操作画面の準備と元の接続の終了の両方を待つ。
func (handoff *viewerHandoff) afterRecovery() func() {
	if !handoff.transition.prepared || handoff.end == nil {
		return nil
	}

	window := handoff.viewer.window

	return func() { window.ExecJS("window.startSandwichHandoff?.()") }
}

func (desktop *runtimeState) endHandoffViewer(handoff *viewerHandoff) {
	desktop.lock.Lock()
	if desktop.handoffViewer != handoff {
		desktop.lock.Unlock()

		return
	}

	original, restore := desktop.window, handoff.transition.ready
	end := handoff.end
	desktop.closeHandoffViewer()
	desktop.lock.Unlock()

	if end != nil {
		end(false)
	}

	if restore && original != nil {
		application.InvokeAsync(func() { showWindow(original) })
	}
}

// closeHandoffViewer は呼び出し側で desktop.lock を保持する。
func (desktop *runtimeState) closeHandoffViewer() {
	handoff := desktop.handoffViewer
	if handoff == nil {
		return
	}

	desktop.handoffViewer = nil

	if handoff.timer != nil {
		handoff.timer.Stop()
	}

	handoff.viewer.shutdown()

	if win := handoff.viewer.window; win != nil {
		application.InvokeAsync(win.Close)
	}
}
