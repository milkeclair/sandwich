package host

import (
	"context"
	"encoding/json"
	"slices"
	"time"
)

type preview struct {
	last   time.Time
	id     int
	done   chan []byte
	cancel context.CancelFunc
}

type candidate struct {
	ID         int    `json:"previewId"`
	Screen     int    `json:"screen"`
	Generation int    `json:"generation"`
	Image      []byte `json:"image"`
}

func (p *preview) discard() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

func (p *preview) close() {
	p.discard()

	if p.done != nil {
		<-p.done
	}
}

func (f *output) spare() bool {
	return !f.pending && f.sender.load.slow == 0 && f.video.rate.bps >= targetBPS/2 && f.video.rate.estimate.Target() >= targetBPS/2
}

func (f *output) prepare(ctx context.Context, cmd command, target frameTarget) {
	view := target.view
	if !view.shown || cmd.Generation != view.Generation || cmd.PreviewID <= 0 {
		return
	}

	if cmd.Kind == "discard" {
		if cmd.PreviewID == f.video.preview.id {
			f.video.preview.discard()
		}

		return
	}

	if cmd.Screen < 0 || cmd.Screen >= len(view.Layout) || cmd.Screen == view.Index || cmd.PreviewID <= f.video.preview.id {
		return
	}

	f.video.preview.discard()

	if !f.spare() || target.channel.BufferedAmount() != 0 || !slices.Equal(view.Layout, target.screens()) {
		return
	}

	f.video.preview.start(ctx, candidate{ID: cmd.PreviewID, Screen: cmd.Screen, Generation: cmd.Generation}, func(wait context.Context) []byte {
		return f.video.thumbnail(wait, view.Layout[cmd.Screen])
	})
}

func (p *preview) start(ctx context.Context, item candidate, read func(context.Context) []byte) {
	const interval = 200 * time.Millisecond
	if p.done != nil || time.Since(p.last) < interval {
		return
	}

	wait, cancel := context.WithTimeout(ctx, interval)
	done := make(chan []byte, 1)
	p.last, p.cancel, p.id, p.done = time.Now(), cancel, item.ID, done

	go func() {
		defer cancel()
		defer close(done)
		item.Image = read(wait)

		if len(item.Image) == 0 || wait.Err() != nil {
			return
		}

		encoded, err := json.Marshal(item)
		if err == nil {
			done <- encoded
		}
	}()
}

func (p *preview) take() []byte {
	select {
	case encoded := <-p.done:
		p.done = nil
		if p.cancel == nil {
			return nil
		}

		p.discard()

		return encoded
	default:
		return nil
	}
}

func (f *output) publishPreview(ctx context.Context, target frameTarget) {
	encoded := f.video.preview.take()
	if len(encoded) == 0 || !target.view.shown || !f.spare() || ctx.Err() != nil || target.channel.BufferedAmount() != 0 {
		return
	}

	_ = target.channel.SendText(string(encoded))
}
