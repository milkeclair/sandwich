package main

import (
	"runtime"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type viewerHandoff struct {
	viewer     *runtimeState
	local      string
	timer      *time.Timer
	end        func(bool)
	transition handoffState
}

type handoffState struct {
	source          authentication.Purpose
	ready, prepared bool
}

func waitsForRecoveryEnd(source authentication.Purpose) bool {
	return source == authentication.VNC || source == authentication.PhysicalSignIn
}

func (desktop *runtimeState) receiveWindow(win application.Window, input webMessage) {
	desktop.lock.Lock()
	handoff := desktop.handoffViewer
	secondary := handoff != nil && handoff.viewer.window == win
	primary := handoff != nil && !handoff.transition.ready && desktop.window == win
	desktop.lock.Unlock()

	if !secondary {
		if primary && desktop.isHandoffCancelled(input) {
			desktop.endHandoffViewer(handoff)
		}

		desktop.receive(win, input)

		return
	}

	desktop.receiveHandoffWindow(handoff, input)
}

func (desktop *runtimeState) receiveHandoffWindow(handoff *viewerHandoff, input webMessage) {
	viewer := handoff.viewer
	if !allowed(input, sender{platform: runtime.GOOS, token: viewer.token}) {
		return
	}

	switch input.text {
	case "sandwich:" + viewer.token + ":handoff:prepared":
		desktop.confirmHandoffPrepared(handoff)
	case "sandwich:" + viewer.token + ":handoff:ready":
		desktop.showHandoffViewer(handoff)
	case "sandwich:" + viewer.token + ":handoff:ended":
		go desktop.endHandoffViewer(handoff)
	default:
		viewer.receive(viewer.window, input)
	}
}

func (desktop *runtimeState) holdHandoffEnd(local string, end func(bool)) bool {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	handoff := desktop.handoffViewer
	if handoff == nil || handoff.local != local || handoff.transition.ready {
		return false
	}

	handoff.end = end

	return true
}

func (desktop *runtimeState) showHandoffViewer(handoff *viewerHandoff) {
	desktop.lock.Lock()

	if desktop.handoffViewer != handoff || handoff.transition.ready || handoff.timer == nil {
		desktop.lock.Unlock()

		return
	}

	handoff.transition.ready = true
	handoff.timer.Stop()
	desktop.closePanel()
	original, next := desktop.window, handoff.viewer.window
	end := handoff.end
	desktop.lock.Unlock()

	showWindow(next)
	original.Hide()

	if end != nil {
		end(true)
	}
}
