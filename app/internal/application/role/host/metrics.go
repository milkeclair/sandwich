package host

import (
	"slices"
	"time"
)

type timings struct {
	capture time.Duration
	convert time.Duration
}

type samples struct {
	captures, conversions, encodes, writes, waits, sizes []int64
}

type measurements struct {
	samples
	frame                         timings
	start                         time.Time
	coalesced, buffered, overlaps int
}

type sample struct {
	elapsed, write, wait time.Duration
	size                 int
}

func (m *measurements) record(frame timings, sample sample) {
	m.captures = append(m.captures, frame.capture.Microseconds())
	m.conversions = append(m.conversions, frame.convert.Microseconds())
	m.encodes = append(m.encodes, (sample.elapsed - frame.convert).Microseconds())
	m.writes = append(m.writes, sample.write.Microseconds())
	m.waits = append(m.waits, sample.wait.Microseconds())
	m.sizes = append(m.sizes, int64(sample.size))
}

type summary map[string]int64

func (report summary) summarize(name string, values []int64) {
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
	out := summary{
		"hostIntervalUs":   now.Sub(m.start).Microseconds(),
		"hostOverlaps":     int64(m.overlaps),
		"hostFrames":       int64(len(m.writes)),
		"hostBuffered":     int64(m.coalesced + m.buffered),
		"hostCoalesced":    int64(m.coalesced),
		"hostBackpressure": int64(m.buffered),
	}
	if len(m.writes) > 0 {
		out.summarize("captureUs", m.captures)
		out.summarize("convertUs", m.conversions)
		out.summarize("compressUs", m.encodes)
		out.summarize("writeUs", m.writes)
		out.summarize("paceUs", m.waits)
		out.summarize("frameBytes", m.sizes)
	}

	m.start = now
	m.coalesced, m.buffered, m.overlaps = 0, 0, 0
	m.captures = m.captures[:0]
	m.conversions = m.conversions[:0]
	m.encodes = m.encodes[:0]
	m.writes = m.writes[:0]
	m.waits = m.waits[:0]
	m.sizes = m.sizes[:0]

	return out
}

type playback struct {
	view   selection
	ticker *time.Ticker
}

func (f *output) configure(cmd command, playback playback) {
	view, ticker := playback.view, playback.ticker
	if cmd.Generation != view.Generation {
		return
	}

	if view.shown && cmd.Kind == "quality" {
		f.size.fixed = cmd.Fixed
		f.sender.load = pressure{}
		f.cadence = cadence{}

		return
	}

	if cmd.Kind == "rate" {
		if !f.video.setRate(cmd.FPS) {
			return
		}

		f.video.preview.discard()
		f.sender.load = pressure{}
		ticker.Reset(f.video.interval)

		f.last = nil
		if f.metrics != nil {
			f.metrics = &measurements{start: time.Now()}
		}
	} else if view.shown && cmd.Kind == "metrics" {
		f.metrics = nil
		f.moves.measure(cmd.Enabled)

		if cmd.Enabled {
			f.metrics = &measurements{start: time.Now()}
		}
	}
}
