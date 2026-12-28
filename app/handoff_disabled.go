//go:build !freerdp || !cgo

package main

import "github.com/wailsapp/wails/v3/pkg/application"

type runtimeState struct {
	runtimeStateCore
}

func (*runtimeState) closeHandoffViewer() {}

func (desktop *runtimeState) receiveWindow(win application.Window, input webMessage) {
	desktop.receive(win, input)
}
