package main

import (
	"context"
	"runtime"
	"strings"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/application/receiver"
	"github.com/milkeclair/sandwich/app/internal/application/role/host"
	"github.com/milkeclair/sandwich/app/internal/application/role/viewer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type desktopPanel interface {
	Login(string)
	Handle(string)
	Close()
}

type windowSet struct {
	window     application.Window
	panel      desktopPanel
	tray       trayStatus
	app        *application.App
	removeHook func()
}

type services struct {
	cancelCloud context.CancelFunc
	board       clipboardSession
	updates     updater
	pulse       heartbeat
	host        receiver.Host
	viewer      viewer.Session
}

type configuration struct {
	token, file, setup, origin string
	consoleHandoff             func(context.Context) error
	handoffGeneration          uint64
}

type windowControl struct {
	resumeCloud         func()
	handoffViewer       *viewerHandoff
	administrativeSetup *administrativeSetup
}

type runtimeState struct {
	windowSet
	services
	configuration
	windowControl
	lock sync.Mutex
}

func (desktop *runtimeState) shutdown() {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.cancelCloud != nil {
		desktop.cancelCloud()
	}

	desktop.cancelAdministrativeSetup()
	desktop.closeHandoffViewer()
	desktop.resumeCloud = nil
	desktop.updates.stop()
	desktop.pulse.stop()
	desktop.closePanel()
	desktop.viewer.Close()
	desktop.host.Close()
}

func (desktop *runtimeState) receive(win application.Window, input webMessage) {
	msg := input.text
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.cloudMessage(win, input) {
		return
	}

	if desktop.origin == "" {
		desktop.configure(win, msg)

		return
	}

	if desktop.host.Session == nil || !allowed(input, sender{platform: runtime.GOOS, token: desktop.token}) {
		return
	}

	if desktop.token != "" {
		msg = "sandwich:" + strings.TrimPrefix(msg, "sandwich:"+desktop.token+":")
	}

	desktop.dispatch(win, msg)
}

func (desktop *runtimeState) dispatch(win application.Window, msg string) {
	if desktop.listeningMessage(msg, win) || desktop.endpointMessage(msg, win) || desktop.handleUpdate(msg, win) {
		return
	}

	if desktop.viewerMessage(win, msg) {
		return
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:signal:"); ok {
		desktop.host.Signals.Handle(raw, signaling.Window{Open: browser(desktop.app, win), Reply: func(payload string) { win.ExecJS("window.signalReply?.(" + payload + ")") }})

		return
	}

	if desktop.token != "" && desktop.handleOutput(win, msg) {
		return
	}

	if desktop.windowMessage(win, msg) {
		return
	}

	if desktop.deviceMessage(win, msg) {
		return
	}

	var start func(string) bool
	if runtime.GOOS == osAndroid {
		start = desktop.host.Devices.StartHost
	}

	desktop.host.Session.Receive(strings.TrimPrefix(msg, "sandwich:"), host.Callbacks{Start: start, Reply: func(reply string) {
		win.ExecJS("window.sandwichReply?.(" + reply + ")")
	}})
}
