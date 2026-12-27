package main

import (
	"encoding/json"
	"runtime"
	"time"

	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/application/receiver"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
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

type handoffTarget struct {
	local  string
	device pairing.Device
	source authentication.Purpose
}

func waitsForRecoveryEnd(source authentication.Purpose) bool {
	return source == authentication.VNC || source == authentication.PhysicalSignIn
}

func (desktop *runtimeState) beginHandoffViewer(target handoffTarget) {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.handoffViewer != nil || desktop.origin == "" || desktop.panel == nil || desktop.window == nil {
		return
	}

	nonce := uuid.NewString()

	payload, err := json.Marshal(struct {
		Device pairing.Device `json:"device"`
		Local  string         `json:"local"`
		Wait   bool           `json:"wait"`
	}{Device: target.device, Local: nonce, Wait: waitsForRecoveryEnd(target.source)})
	if err != nil {
		return
	}

	viewer := &runtimeState{}
	viewer.origin, viewer.file, viewer.token = desktop.origin, desktop.file, uuid.NewString()
	viewer.host.ConfigureHandoffViewer(receiver.ViewerConfig{File: desktop.file, Origin: desktop.origin, Source: target.source})

	if !viewer.host.Devices.ExpectDesktop(target.device, nonce) {
		viewer.host.Close()

		return
	}

	handoff := &viewerHandoff{viewer: viewer, local: target.local, transition: handoffState{source: target.source}}
	desktop.handoffViewer = handoff

	application.InvokeAsync(func() { desktop.openHandoffWindow(handoff, string(payload)) })
}

func (desktop *runtimeState) openHandoffWindow(handoff *viewerHandoff, payload string) {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.handoffViewer != handoff {
		return
	}

	options := windowFor(handoff.viewer.token, "window.sandwichHandoff="+payload+";")
	options.Hidden = true
	win := desktop.app.Window.NewWithOptions(options)
	handoff.viewer.app = desktop.app
	handoff.viewer.window = win

	if handoff.transition.source == authentication.RDP {
		desktop.limitHandoffViewer(handoff)
	}

	win.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
		go desktop.endHandoffViewer(handoff)
	})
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
