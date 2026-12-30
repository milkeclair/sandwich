package host

import (
	"encoding/json"
	"image"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

func (view selection) cursorSupport() bool {
	return platform.SupportsCursor || (view.Index >= 0 && view.Index < len(view.Layout) && view.Layout[view.Index].Portal.Cursor != nil)
}

type cursorSample struct {
	Screen     int  `json:"screen"`
	Generation int  `json:"generation"`
	Cursor     bool `json:"cursor"`
	X          int  `json:"x"`
	Y          int  `json:"y"`
}

type cursorUpdate struct {
	sample cursorSample
	ack    uint32
	icon   string
}

type cursorPacket struct {
	cursorSample
	Ack  uint32 `json:"ack"`
	Icon string `json:"icon,omitempty"`
}

type cursorFeed struct {
	last   cursorUpdate
	sent   time.Time
	ack    atomic.Uint32
	cancel chan struct{}
	done   chan struct{}
}

func (view selection) cursor(point image.Point, visible bool) cursorSample {
	const maximum = 65535
	sample := cursorSample{Screen: view.Index, Generation: view.Generation}
	rect := view.Layout[view.Index].Bounds
	// 共有していないモニター上の座標を相手に渡さない。
	if !visible || !point.In(rect) {
		return sample
	}

	sample.Cursor = true
	sample.X = (point.X - rect.Min.X) * maximum / max(1, rect.Dx()-1)
	sample.Y = (point.Y - rect.Min.Y) * maximum / max(1, rect.Dy()-1)

	return sample
}

type cursorWire interface {
	BufferedAmount() uint64
	SendText(string) error
}

func (feed *cursorFeed) start(view selection, channel cursorWire) {
	feed.stop()
	feed.cancel = make(chan struct{})
	feed.done = make(chan struct{})
	feed.ack.Store(0)
	feed.sent = time.Time{}
	go feed.run(view, channel)
}

func (feed *cursorFeed) stop() {
	if feed.cancel != nil {
		close(feed.cancel)
		<-feed.done
		feed.cancel = nil
	}
}

func (feed *cursorFeed) run(view selection, channel cursorWire) {
	defer close(feed.done)
	const frequency = 60
	timer := time.NewTicker(time.Second / frequency)
	defer timer.Stop()
	var pointer platform.Pointer

	remote := view.Layout[view.Index].Portal.Cursor
	if remote != nil {
		defer remote.Close()
	}

	for {
		select {
		case <-feed.cancel:
			return
		case <-timer.C:
			if channel.BufferedAmount() != 0 {
				continue
			}

			// 取得中に次の移動が適用されても、新しい番号を古い位置に付けない。
			ack := feed.ack.Load()

			current, ok := view.readCursor(&pointer)
			if !ok {
				continue
			}

			current.ack = ack
			if !feed.send(current, channel) {
				return
			}
		}
	}
}

func (feed *cursorFeed) send(current cursorUpdate, channel cursorWire) bool {
	if current == feed.last && time.Since(feed.sent) < time.Second {
		return true
	}

	packet := cursorPacket{cursorSample: current.sample, Ack: current.ack, Icon: current.icon}
	if current.icon == feed.last.icon && !feed.sent.IsZero() {
		packet.Icon = ""
	} else if current.icon == "" && feed.last.icon != "" {
		packet.Icon = "-"
	}

	body, err := json.Marshal(packet)
	if err != nil || channel.SendText(string(body)) != nil {
		return false
	}

	feed.last, feed.sent = current, time.Now()

	return true
}

func (feed *cursorFeed) confirm(cmd command, view selection) {
	if cmd.Kind == moveInput && cmd.Motion != 0 && cmd.Generation == view.Generation && view.shown {
		feed.ack.Store(cmd.Motion)
	}
}

func (view selection) embeddedCursor() bool {
	return view.Index >= 0 && view.Index < len(view.Layout) && view.Layout[view.Index].Portal.EmbeddedCursor
}

func (view selection) readCursor(pointer *platform.Pointer) (cursorUpdate, bool) {
	display := view.Layout[view.Index]
	if remote := display.Portal.Cursor; remote != nil {
		point, visible, icon, ready := remote.Sample()
		if !ready {
			return cursorUpdate{}, false
		}

		return view.remoteCursor(pointerImage{position: point, visible: visible, icon: icon}), true
	}

	current := cursorUpdate{sample: view.cursor(pointer.Read())}
	if current.sample.Cursor {
		current.icon = pointer.Icon()
	}

	return current, true
}
