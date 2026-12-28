//go:build freerdp && cgo

package main

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/application/receiver"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type handoffSource struct {
	local  string
	source authentication.Purpose
}

type handoffTarget struct {
	local  string
	device pairing.Device
	source authentication.Purpose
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
	}{Device: target.device, Local: nonce, Wait: awaitsRecovery(target.source)})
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

	handoff := &viewerHandoff{viewer: viewer, handoffSource: handoffSource{local: target.local, source: target.source}}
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

	if handoff.source == authentication.RDP {
		desktop.limitHandoffViewer(handoff)
	}

	win.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
		go desktop.endHandoffViewer(handoff)
	})
}

func (desktop *runtimeState) limitHandoffViewer(handoff *viewerHandoff) {
	handoff.timer = time.AfterFunc(session.LoginTimeout, func() { desktop.endHandoffViewer(handoff) })
}
