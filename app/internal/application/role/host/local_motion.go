package host

import (
	"encoding/json"
	"time"
)

type localLog struct {
	enabled func() bool
	notify  func(string, string)
	base    map[string]int64
	next    time.Time
}

func (m *moveReport) poll(now time.Time) {
	local := &m.local
	if local.enabled == nil || !local.enabled() {
		if local.base != nil {
			local.base = nil
			m.release()
		}

		return
	}

	if local.base == nil {
		m.start()
		local.base = m.snapshot()
		local.next = now.Add(time.Second)

		return
	}

	if !now.Before(local.next) {
		m.publish()
		local.next = now.Add(time.Second)
	}
}

func (m *moveReport) publish() {
	payload, err := json.Marshal(m.since(m.local.base))
	if err == nil && m.local.notify != nil {
		m.local.notify("hostMoves", string(payload))
	}
}
