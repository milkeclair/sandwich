package host

import (
	"maps"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type moveReport struct {
	gate   *input.Gate
	local  localLog
	remote map[string]int64
	totals map[string]int64
}

func (m *moveReport) measure(enabled bool) {
	if enabled {
		m.start()
		m.remote = m.snapshot()
	} else {
		m.remote = nil
		m.release()
	}
}

func (m *moveReport) start() {
	if m.totals != nil {
		return
	}

	m.totals = map[string]int64{"moveReceived": 0}
	if m.gate != nil {
		m.gate.MeasureMoves(true)
	}
}

func (m *moveReport) release() {
	if m.local.base != nil || m.remote != nil || m.totals == nil {
		return
	}

	m.totals = nil
	if m.gate != nil {
		m.gate.MeasureMoves(false)
	}
}

func (m *moveReport) stop() {
	if m.local.base != nil && m.local.enabled() {
		m.publish()
	}

	m.local.base = nil
	m.remote = nil
	m.release()
}

func (m *moveReport) count(field string) {
	if m.totals != nil {
		m.totals[field]++
	}
}

func (m *moveReport) resolve(cmd command, view selection) (input.Event, bool) {
	ready := view.shown && (!cmd.Relative || relativeMouse)
	if cmd.Kind != moveInput {
		if !ready {
			return input.Event{}, false
		}

		return view.event(cmd)
	}

	m.count("moveReceived")

	if !ready {
		m.count("moveHiddenDrop")

		return input.Event{}, false
	}

	event, valid := view.event(cmd)
	switch {
	case cmd.Generation != view.Generation:
		m.count("moveGenerationDrop")
	case !valid:
		m.count("moveInvalidDrop")
	case cmd.Relative:
		m.count("moveRelative")
	}

	return event, valid
}

func (m *moveReport) snapshot() map[string]int64 {
	totals := maps.Clone(m.totals)
	if m.gate != nil {
		m.gate.ReportMoves(totals)
	}

	return totals
}

// 後から計測を始めた側へ、それ以前の移動件数を渡さない。
func (m *moveReport) since(base map[string]int64) map[string]int64 {
	totals := m.snapshot()
	for name, value := range base {
		totals[name] -= value
		if totals[name] == 0 && name != "moveReceived" && name != "moveGate" {
			delete(totals, name)
		}
	}

	return totals
}

func (m *moveReport) write(report map[string]int64) {
	if m.remote != nil {
		maps.Copy(report, m.since(m.remote))
	}
}

func (f *output) stopTracking() {
	f.moves.stop()
	f.cursor.stop()
}
