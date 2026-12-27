package main

import "github.com/wailsapp/wails/v3/pkg/application"

func (desktop *runtimeState) attachReceiver(win application.Window) {
	desktop.host.Signals.AfterLookup(func(attach bool) {
		if attach {
			win.ExecJS(`window.startListening?.("attach")`)
		} else {
			win.ExecJS("window.startListening?.()")
		}
	})
}

func (desktop *runtimeState) listeningMessage(msg string, win application.Window) bool {
	switch msg {
	case "sandwich:startup":
		if !desktop.host.Stopped() {
			desktop.attachReceiver(win)
		}
	case "sandwich:stopListening":
		desktop.cancelAdministrativeSetup()

		if desktop.host.SetPaused(true) != nil {
			win.ExecJS("window.listeningError?.(true)")
		}
	case "sandwich:enableListening", "sandwich:verifyListening":
		desktop.cancelAdministrativeSetup()

		if desktop.host.SetPaused(false) != nil {
			win.ExecJS("window.listeningError?.(false)")
		} else if msg == "sandwich:verifyListening" {
			win.ExecJS(`window.startListening?.("verify")`)
		} else {
			desktop.host.Listen()
			desktop.attachReceiver(win)
		}
	default:
		return false
	}

	return true
}
