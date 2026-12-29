package host

import (
	"encoding/json"
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

const cursorSupport = platform.SupportsCursor

type cursorSample struct {
	Screen     int  `json:"screen"`
	Generation int  `json:"generation"`
	Cursor     bool `json:"cursor"`
	X          int  `json:"x"`
	Y          int  `json:"y"`
}

type cursorFeed struct {
	last    cursorSample
	sent    time.Time
	enabled bool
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

func (feed *cursorFeed) publish(target frameTarget) {
	if !cursorSupport || !feed.enabled || !target.view.shown || target.channel.BufferedAmount() > 0 {
		return
	}

	current := target.view.cursor(platform.Cursor())
	if current == feed.last && time.Since(feed.sent) < time.Second {
		return
	}

	body, err := json.Marshal(current)
	if err != nil || target.channel.SendText(string(body)) != nil {
		return
	}

	feed.last, feed.sent = current, time.Now()
}

func (d *delivery) publish(target frameTarget) {
	d.cursor.publish(target)
	d.text.publish(target)
}
