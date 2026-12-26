package main

import (
	"encoding/json"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/application/receiver"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type viewerHandoff struct {
	viewer *runtimeState
	local  string
	timer  *time.Timer
	end    func()
	ready  bool
}

func (desktop *runtimeState) beginHandoffViewer(local string, target pairing.Device) {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.handoffViewer != nil || desktop.origin == "" || desktop.panel == nil || desktop.window == nil {
		return
	}

	nonce := uuid.NewString()
	payload, err := json.Marshal(struct {
		Device pairing.Device `json:"device"`
		Local  string         `json:"local"`
	}{Device: target, Local: nonce})
	if err != nil {
		return
	}

	viewer := &runtimeState{configuration: configuration{
		origin: desktop.origin, file: desktop.file, token: uuid.NewString(),
	}}
	viewer.host.Configure(receiver.Config{Origin: desktop.origin, File: desktop.file, HandoffViewer: true})

	if !viewer.host.Devices.ExpectDesktop(target, nonce) {
		viewer.host.Close()

		return
	}

	handoff := &viewerHandoff{viewer: viewer, local: local}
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
	handoff.timer = time.AfterFunc(session.LoginTimeout, func() { desktop.endHandoffViewer(handoff) })
	win.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
		go desktop.endHandoffViewer(handoff)
	})
}

func (desktop *runtimeState) receiveWindow(win application.Window, input webMessage) {
	desktop.lock.Lock()
	handoff := desktop.handoffViewer
	secondary := handoff != nil && handoff.viewer.window == win
	primary := handoff != nil && !handoff.ready && desktop.window == win
	desktop.lock.Unlock()

	if !secondary {
		if primary && desktop.isHandoffCancelled(input) {
			desktop.endHandoffViewer(handoff)
		}

		desktop.receive(win, input)

		return
	}

	viewer := handoff.viewer
	source := sender{platform: runtime.GOOS, token: viewer.token}

	if !allowed(input, source) {
		return
	}

	switch input.text {
	case "sandwich:" + viewer.token + ":handoff:ready":
		desktop.showHandoffViewer(handoff)
	case "sandwich:" + viewer.token + ":handoff:ended":
		go desktop.endHandoffViewer(handoff)
	default:
		viewer.receive(win, input)
	}
}

func (desktop *runtimeState) isHandoffCancelled(input webMessage) bool {
	if !allowed(input, sender{platform: runtime.GOOS, token: desktop.token}) {
		return false
	}

	raw, ok := strings.CutPrefix(input.text, "sandwich:"+desktop.token+":signal:")
	if !ok {
		return false
	}

	var command struct{ Action string }

	return json.Unmarshal([]byte(raw), &command) == nil && command.Action == "close"
}

func (desktop *runtimeState) holdHandoffEnd(local string, end func()) bool {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	handoff := desktop.handoffViewer
	if handoff == nil || handoff.local != local || handoff.ready {
		return false
	}

	handoff.end = end

	return true
}

func (desktop *runtimeState) showHandoffViewer(handoff *viewerHandoff) {
	desktop.lock.Lock()

	if desktop.handoffViewer != handoff || handoff.ready {
		desktop.lock.Unlock()

		return
	}

	handoff.ready = true
	handoff.timer.Stop()
	desktop.closePanel()
	original, next := desktop.window, handoff.viewer.window
	end := handoff.end
	desktop.lock.Unlock()

	showWindow(next)
	original.Hide()

	if end != nil {
		end()
	}
}

func (desktop *runtimeState) endHandoffViewer(handoff *viewerHandoff) {
	desktop.lock.Lock()
	if desktop.handoffViewer != handoff {
		desktop.lock.Unlock()

		return
	}

	original, restore := desktop.window, handoff.ready
	end := handoff.end
	desktop.closeHandoffViewer()
	desktop.lock.Unlock()

	if end != nil {
		end()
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
