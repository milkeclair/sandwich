//go:build freerdp && cgo

package main

import "github.com/milkeclair/sandwich/app/internal/security/authentication"

func (session panelSession) finishRecovery(w desktopWindow, end desktopEvent) {
	desktop := session.desktop

	if session.link.Purpose() == authentication.VNC {
		if w.continueVNCHandoff(desktop, end) {
			return
		}
	} else if desktop.holdHandoffEnd(w.id, func(bool) { w.send(end) }) {
		return
	}

	w.send(end)
}

func (w desktopWindow) continueVNCHandoff(desktop *runtimeState, end desktopEvent) bool {
	desktop.lock.Lock()
	handoff := desktop.handoffViewer

	if handoff == nil || handoff.local != w.id || handoff.state.source != authentication.VNC {
		desktop.lock.Unlock()

		return false
	}

	if end.Reason != "handoff" {
		desktop.closeHandoffViewer()
		desktop.lock.Unlock()

		return false
	}

	handoff.end = func(switched bool) {
		if switched {
			end.Reason = ""
		}

		w.send(end)
	}
	desktop.limitHandoffViewer(handoff)
	start := handoff.afterVNC()
	desktop.lock.Unlock()

	w.send(desktopEvent{Kind: "end", Reason: "switching"})

	if start != nil {
		start()
	}

	return true
}
