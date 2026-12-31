package host

import (
	"maps"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type moveReport struct {
	gate   *input.Gate
	totals map[string]int64
}

func (m *moveReport) measure(enabled bool) {
	if m.gate != nil {
		m.gate.MeasureMoves(enabled)
	}

	m.totals = nil
	if enabled {
		m.totals = map[string]int64{"moveReceived": 0}
	}
}

func (m *moveReport) stop() {
	const disabled = false
	m.measure(disabled)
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

func (m *moveReport) write(report map[string]int64) {
	if m.gate != nil {
		m.gate.ReportMoves(report)
	}

	maps.Copy(report, m.totals)
}

func (f *output) stopTracking() {
	f.moves.stop()
	f.cursor.stop()
}
