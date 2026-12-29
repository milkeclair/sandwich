package main

import (
	"runtime"
	"strconv"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func (desktop *runtimeState) windowMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:cursor:"); ok {
		desktop.alignCursor(win, raw)

		return true
	}

	if msg == "sandwich:logout" {
		desktop.cancelAdministrativeSetup()
		desktop.closePanel()
		// 端末鍵で受付を再開できるので、ログイン情報の削除だけでは停止が続かない。
		saved := desktop.host.SetPaused(true) == nil
		success := desktop.host.Signals.Logout() == nil
		win.ExecJS("window.logoutReply?.(" + strconv.FormatBool(success) + "," + strconv.FormatBool(saved) + ")")

		return true
	}

	if desktop.releaseMessage(win, msg) || desktop.fullscreen(win, msg) || desktop.pointerRequest(win, msg) {
		return true
	}

	if mode, ok := strings.CutPrefix(msg, "sandwich:tray:"); ok && runtime.GOOS != osAndroid {
		desktop.trayMessage(win, mode)

		return true
	}

	if msg == "sandwich:minimise" {
		win.Minimise()

		return true
	}

	return false
}

func (desktop *runtimeState) deviceMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:administrative:"); ok {
		desktop.prepareAdministrative(win, raw)

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:recovery:"); ok {
		desktop.replyRecoveryGrant(win, raw)

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:devices:"); ok {
		payload, local := desktop.host.Devices.Handle(raw, desktop.host.Session.Busy())
		win.ExecJS("window.deviceReply?.(" + payload + ")")

		if local != "" {
			desktop.host.Signals.Begin(local)
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:directory:"); ok {
		devices, busy, claim := desktop.host.Devices, desktop.host.Session.Busy(), desktop.host.Signals.ClaimEnrollment
		go func() {
			win.ExecJS("window.deviceReply?.(" + devices.Directory(raw, wailsapi.DirectoryAccess{Busy: busy, Claim: claim}) + ")")
		}()

		return true
	}

	return false
}

func (desktop *runtimeState) replyRecoveryGrant(win application.Window, raw string) {
	if (runtime.GOOS != osWindows && runtime.GOOS != osLinux) || desktop.window == nil || desktop.window != win {
		return
	}

	local := desktop.host.Stopped() && !desktop.host.Busy() && input.CanGrant()
	payload := desktop.host.Devices.Grants(raw, local)
	win.ExecJS("window.deviceReply?.(" + payload + ")")
}

// 呼び出し側でstate.lockを保持する。
func (desktop *runtimeState) closePanel() {
	if desktop.panel != nil {
		desktop.panel.Close()
		desktop.panel = nil
	}
}

func (desktop *runtimeState) viewerMessage(win application.Window, msg string) bool {
	if raw, ok := strings.CutPrefix(msg, "sandwich:desktop:"); ok {
		if desktop.panel == nil || desktop.window == nil || desktop.window != win {
			return true
		}

		if reply, login := strings.CutPrefix(raw, "login:"); login {
			desktop.panel.Login(reply)
		} else {
			desktop.panel.Handle(raw)
		}

		return true
	}

	if raw, ok := strings.CutPrefix(msg, "sandwich:viewer:"); ok && runtime.GOOS == osLinux {
		desktop.viewer.Handle(raw, func(payload string) { win.ExecJS("window.viewerReply?.(" + payload + ")") })

		return true
	}

	return false
}
