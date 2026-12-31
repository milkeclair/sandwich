package input

import "testing"

const testMove = `{"id":"12345678-1234-1234-1234-123456789012","kind":"move","seq":1,"monitor":1,"x":587,"y":-314}`

func TestMotionDisabled(t *testing.T) {
	gate := active(&recorder{})
	gate.Receive(testMove, ignore)
	report := map[string]int64{}
	gate.ReportMoves(report)

	if len(report) != 0 {
		t.Fatal(report)
	}
}

func TestMotionTotals(t *testing.T) {
	gate := active(&recorder{})
	gate.MeasureMoves(true)
	gate.Receive(testMove, ignore)
	report := map[string]int64{}
	gate.ReportMoves(report)

	if report["moveGate"] != 1 || len(report) != 1 {
		t.Fatal(report)
	}
}

func TestMotionReset(t *testing.T) {
	gate := active(&recorder{})
	gate.MeasureMoves(true)
	gate.Receive(testMove, ignore)
	gate.MeasureMoves(false)
	gate.MeasureMoves(true)
	report := map[string]int64{}
	gate.ReportMoves(report)

	if report["moveGate"] != 0 {
		t.Fatal(report)
	}
}

func TestMotionMonitor(t *testing.T) {
	probe := startFocusTest(t)
	probe.gate.MeasureMoves(true)
	probe.send(t, Event{Kind: focusEvent, Seq: 1, Monitor: 2})
	probe.send(t, Event{Kind: moveEvent, Seq: 2, Monitor: 1})
	report := map[string]int64{}
	probe.gate.ReportMoves(report)

	if report["moveMonitorDrop"] != 1 {
		t.Fatal(report)
	}
}
