package main

import "time"

type heartbeat struct {
	done chan struct{}
}

// set と stop は runtimeState のロック下で呼ぶ。
func (h *heartbeat) set(viewing bool, send func()) {
	if !viewing {
		h.stop()

		return
	}

	if h.done != nil {
		return
	}

	done := make(chan struct{})
	h.done = done
	go func() {
		const interval = 900 * time.Millisecond
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				send()
			}
		}
	}()
}

func (h *heartbeat) stop() {
	if h.done != nil {
		close(h.done)
		h.done = nil
	}
}
