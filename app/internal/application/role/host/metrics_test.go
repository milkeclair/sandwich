package host

import (
	"testing"
	"time"
)

func TestStageTime(t *testing.T) {
	now := time.Now()
	m := measurements{start: now}
	m.record(timings{capture: 3 * time.Millisecond, convert: time.Millisecond}, sample{elapsed: 5 * time.Millisecond, write: 2 * time.Millisecond, size: 100})

	report := m.report(now.Add(time.Second))
	if report["compressUsMean"] != 4000 {
		t.Fatal("色変換の時間を符号化に重複して計上した", report)
	}
}

func TestPercentile(t *testing.T) {
	m := measurements{start: time.Now()}
	for i := 20; i > 0; i-- {
		m.record(timings{}, sample{elapsed: 0, write: time.Duration(i) * time.Microsecond, size: 100})
	}

	if report := m.report(time.Now()); report["writeUsP95"] != 19 {
		t.Fatal("送出時間の95パーセンタイル", report)
	}
}

func TestNextInterval(t *testing.T) {
	now := time.Now()
	m := measurements{start: now, buffered: 1}
	m.record(timings{}, sample{elapsed: 0, write: 0, size: 100})
	m.report(now.Add(time.Second))

	report := m.report(now.Add(2 * time.Second))
	if _, ok := report["frameBytesMax"]; ok || report["hostFrames"] != 0 || report["hostBuffered"] != 0 {
		t.Fatal("前の区間の記録が残った", report)
	}
}

func TestStaleMetrics(t *testing.T) {
	view := displays()
	view.shown = true
	frames := output{}
	frames.configure(command{Kind: "metrics", Enabled: true, Generation: 1}, playback{view: view, ticker: nil})

	if frames.metrics != nil {
		t.Fatal("前のモニターでの計測要求を受理した")
	}
}

func TestStopMetrics(t *testing.T) {
	view := displays()
	view.shown = true
	frames := output{}
	frames.configure(command{Kind: "metrics", Enabled: true}, playback{view: view, ticker: nil})

	if frames.metrics == nil {
		t.Fatal("計測を開始できない")
	}

	frames.configure(command{Kind: "metrics"}, playback{view: view, ticker: nil})

	if frames.metrics != nil {
		t.Fatal("計測終了後に記録が残った")
	}
}
