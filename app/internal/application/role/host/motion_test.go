package host

import "testing"

func TestMotionGeneration(t *testing.T) {
	var frames output
	view := displays()
	view.shown = true
	view.Generation = 2
	frames.configure(command{Kind: "metrics", Generation: 2, Enabled: true}, playback{view: view})
	frames.control(command{Kind: moveInput, Generation: 1}, controls{view: &view})
	report := map[string]int64{}
	frames.moves.write(report)

	if report["moveReceived"] != 1 || report["moveGenerationDrop"] != 1 {
		t.Fatal(report)
	}
}

func TestMotionHidden(t *testing.T) {
	var report moveReport
	const enabled = true
	report.measure(enabled)

	_, accepted := report.resolve(command{Kind: moveInput}, displays())
	if accepted || report.totals["moveHiddenDrop"] != 1 {
		t.Fatal(report)
	}
}

func TestMotionDisabled(t *testing.T) {
	var report moveReport
	view := displays()
	view.shown = true

	_, accepted := report.resolve(command{Kind: moveInput}, view)
	if !accepted || report.totals != nil {
		t.Fatal(report)
	}
}

func TestMotionInvalid(t *testing.T) {
	var report moveReport
	const enabled = true
	report.measure(enabled)
	view := displays()
	view.shown = true

	_, accepted := report.resolve(command{Kind: moveInput, Y: -1}, view)
	if accepted || report.totals["moveInvalidDrop"] != 1 {
		t.Fatal(report)
	}
}
