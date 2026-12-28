//go:build freerdp && cgo

package main

func (session panelSession) finishRecovery(window desktopWindow, end desktopEvent) {
	desktop := session.desktop

	if awaitsRecovery(session.link.Purpose()) {
		if window.continueRecoveryHandoff(desktop, end) {
			return
		}
	} else if desktop.holdHandoffEnd(window.id, func(bool) { window.send(end) }) {
		return
	}

	window.send(end)
}

func (w desktopWindow) continueRecoveryHandoff(desktop *runtimeState, end desktopEvent) bool {
	desktop.lock.Lock()
	handoff := desktop.handoffViewer

	if handoff == nil || handoff.local != w.id || !awaitsRecovery(handoff.source) {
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
	start := handoff.afterRecovery()
	desktop.lock.Unlock()

	w.send(desktopEvent{Kind: "end", Reason: "switching"})

	if start != nil {
		start()
	}

	return true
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
