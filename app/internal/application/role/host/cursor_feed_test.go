package host

import (
	"encoding/json"
	"testing"
	"testing/synctest"
	"time"
)

type cursorSink struct{ samples []cursorPacket }

func (*cursorSink) BufferedAmount() uint64 { return 0 }

func (sink *cursorSink) SendText(body string) error {
	var packet cursorPacket
	if err := json.Unmarshal([]byte(body), &packet); err != nil {
		return err
	}

	sink.samples = append(sink.samples, packet)

	return nil
}

func TestCursorIndependent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var feed cursorFeed
		sink := new(cursorSink)
		view := cursorScreen()
		view.shown = true
		view.Layout[0].Bounds.Max = view.Layout[0].Bounds.Min
		feed.start(view, sink)
		defer feed.stop()
		const interval = 20 * time.Millisecond
		time.Sleep(interval)
		feed.confirm(command{Kind: moveInput, Motion: 1, Generation: 2}, view)
		time.Sleep(interval)
		feed.stop()
		time.Sleep(2 * time.Second)

		if len(sink.samples) != 2 || sink.samples[1].Ack != 1 {
			t.Fatal(sink.samples)
		}
	})
}

func TestCursorChange(t *testing.T) {
	var feed cursorFeed
	sink := new(cursorSink)
	sample := cursorUpdate{sample: cursorSample{Cursor: true}, icon: "arrow"}
	feed.send(sample, sink)
	sample.sample.X++
	feed.send(sample, sink)
	sample.icon = "hand"
	feed.send(sample, sink)

	if sink.samples[0].Icon != "arrow" || sink.samples[1].Icon != "" || sink.samples[2].Icon != "hand" {
		t.Fatal(sink.samples)
	}
}
