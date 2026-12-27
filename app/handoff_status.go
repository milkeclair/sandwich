package main

// handoffStatus は通常共有の終了後、準備用の受付を通常の受付に戻す。
func (desktop *runtimeState) handoffStatus(generation uint64) func(string) {
	var active bool

	return func(local string) {
		desktop.tray.share(local)

		if local != "" {
			active = true

			return
		}

		if active {
			go desktop.finishHandoff(generation)
		}
	}
}

func (desktop *runtimeState) finishHandoff(generation uint64) {
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if desktop.handoffGeneration != generation || desktop.consoleHandoff == nil || desktop.host.Signals == nil {
		return
	}

	desktop.consoleHandoff = nil
	desktop.useEndpoint(desktop.origin)
	desktop.host.Listen()
}
