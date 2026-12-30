package main

import (
	"encoding/json"
	"runtime"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/device/clipboard"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type clipboardSession struct {
	local  string
	mirror *clipboard.Mirror
}

var androidClipboard clipboard.Inbox

type localBoard struct{ desktop *runtimeState }

func (desktop *runtimeState) clipPort() clipboard.Port {
	if runtime.GOOS == osAndroid {
		return androidClipboard
	}

	return localBoard{desktop: desktop}
}

func (b localBoard) Text() (string, bool) {
	if b.desktop.app == nil {
		return "", false
	}

	return b.desktop.app.Clipboard.Text()
}

func (b localBoard) SetText(text string) bool {
	return b.desktop.app != nil && b.desktop.app.Clipboard.SetText(text)
}

type clipRequest struct{ ID, Action, Value string }

func (desktop *runtimeState) syncText(win application.Window, msg string) bool {
	raw, ok := strings.CutPrefix(msg, "sandwich:clipboard:")
	if !ok {
		return false
	}

	var req clipRequest

	const maximum = 12 << 10
	if desktop.window != win || desktop.token == "" || len(raw) > maximum || json.Unmarshal([]byte(raw), &req) != nil || req.ID == "" {
		return true
	}

	desktop.transfer(win, req)

	return true
}

func (desktop *runtimeState) transfer(win application.Window, req clipRequest) {
	board := &desktop.board
	if req.Action == "stop" && board.local == req.ID {
		*board = clipboardSession{}

		return
	}

	if !desktop.host.Devices.Viewing(req.ID) {
		return
	}

	if req.Action == "start" {
		*board = clipboardSession{local: req.ID, mirror: clipboard.Start(desktop.clipPort())}

		return
	}

	if board.local != req.ID || board.mirror == nil {
		return
	}

	switch req.Action {
	case "read":
		if value := board.mirror.Changes(); value != "" {
			payload, _ := json.Marshal([]string{req.ID, value})
			win.ExecJS("window.textReply?.(..." + string(payload) + ")")
		}
	case "write":
		board.mirror.Receive(req.Value)
	}
}
