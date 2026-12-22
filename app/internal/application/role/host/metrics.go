package host

import (
	"slices"
	"time"
)

type timings struct {
	capture time.Duration
	convert time.Duration
}

type measurements struct {
	frame                                         timings
	start                                         time.Time
	captures, conversions, encodes, writes, sizes []int64
	skipped                                       int
}

func (m *measurements) record(frame timings, elapsed, write time.Duration, size int) {
	m.captures = append(m.captures, frame.capture.Microseconds())
	m.conversions = append(m.conversions, frame.convert.Microseconds())
	m.encodes = append(m.encodes, (elapsed - frame.convert).Microseconds())
	m.writes = append(m.writes, write.Microseconds())
	m.sizes = append(m.sizes, int64(size))
}

func summarize(report map[string]int64, name string, values []int64) {
	const percentile, base = 95, 100

	var sum int64
	for _, value := range values {
		sum += value
	}

	slices.Sort(values)
	report[name+"Mean"] = sum / int64(len(values))
	report[name+"P95"] = values[(len(values)*percentile-1)/base]
	report[name+"Max"] = values[len(values)-1]
}

// 今回送る映像の書き込みはまだ終わっていないので、前回までの完了分を集計する。
func (m *measurements) report(now time.Time) map[string]int64 {
	out := map[string]int64{
		"hostIntervalUs": now.Sub(m.start).Microseconds(),
		"hostFrames":     int64(len(m.writes)),
		"hostBuffered":   int64(m.skipped),
	}
	if len(m.writes) > 0 {
		summarize(out, "captureUs", m.captures)
		summarize(out, "convertUs", m.conversions)
		summarize(out, "compressUs", m.encodes)
		summarize(out, "writeUs", m.writes)
		summarize(out, "frameBytes", m.sizes)
	}

	m.start = now
	m.skipped = 0
	m.captures = m.captures[:0]
	m.conversions = m.conversions[:0]
	m.encodes = m.encodes[:0]
	m.writes = m.writes[:0]
	m.sizes = m.sizes[:0]

	return out
}

func (f *output) configure(cmd command, view selection, ticker *time.Ticker) {
	if cmd.Generation != view.Generation {
		return
	}

	if cmd.Kind == "rate" {
		if !f.video.setRate(cmd.FPS) {
			return
		}

		f.load = pressure{}
		ticker.Reset(f.video.interval)

		f.last = nil
		if f.metrics != nil {
			f.metrics = &measurements{start: time.Now()}
		}
	} else if view.shown && cmd.Kind == "metrics" {
		f.metrics = nil
		if cmd.Enabled {
			f.metrics = &measurements{start: time.Now()}
		}
	}
}
