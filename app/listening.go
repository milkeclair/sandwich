package main

import "github.com/wailsapp/wails/v3/pkg/application"

func (state *runtimeState) attachReceiver(win application.Window) {
	state.host.Signals.AfterLookup(func() { win.ExecJS("window.startListening?.()") })
}

func (state *runtimeState) listeningMessage(msg string, win application.Window) bool {
	switch msg {
	case "sandwich:startup":
		if !state.host.Stopped() {
			state.attachReceiver(win)
		}
	case "sandwich:stopListening":
		if state.host.SetPaused(true) != nil {
			win.ExecJS("window.listeningError?.(true)")
		}
	case "sandwich:enableListening", "sandwich:verifyListening":
		if state.host.SetPaused(false) != nil {
			win.ExecJS("window.listeningError?.(false)")
		} else if msg == "sandwich:verifyListening" {
			win.ExecJS("window.startListening?.(true)")
		} else {
			state.host.Listen()
			state.attachReceiver(win)
		}
	default:
		return false
	}

	return true
}
