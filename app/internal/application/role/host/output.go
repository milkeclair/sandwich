package host

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/pion/webrtc/v4"
)

type adaptation struct {
	load pressure
	size resolution
}

type lastFrame struct {
	last    []byte
	sent    time.Time
	pending bool
}

type output struct {
	adaptation
	lastFrame
	sender  pacer
	video   *video
	metrics *measurements
}

func (f *output) draw(ctx context.Context, channel *webrtc.DataChannel, view selection, desk desktop) string {
	if ctx.Err() != nil {
		return end
	}

	screens := view.Layout
	if !slices.Equal(screens, desk.screens()) {
		return "画面構成が変わりました。再接続してください。"
	}

	if channel.BufferedAmount() > maxBuffer {
		if f.metrics != nil {
			f.metrics.skipped++
		}

		return ""
	}

	f.video.refresh(view.Index)

	var timing *timings
	if f.metrics != nil {
		timing = &f.metrics.frame
	}

	started := time.Now()
	f.video.rate.update(started, f.video.rate.estimate.Target())
	f.sender.bps = int64(f.video.rate.bps)
	encoded, elapsed := f.video.snapshot(screens[view.Index], f.video.fps, f.video.rate.bps, &f.size, timing)

	if ctx.Err() != nil {
		return end
	}

	if encoded == nil {
		return "画面取得または映像の圧縮に失敗しました。"
	}

	if len(encoded) == 0 {
		return ""
	}

	if len(f.video.tracks) > 0 {
		reason := f.sendVideo(ctx, channel, view, encoded, elapsed, started)
		f.load.record(time.Since(started))

		return reason
	}

	if bytes.Equal(encoded, f.last) && time.Since(f.sent) < time.Second {
		return ""
	}

	if !sendFrame(ctx, channel, view, encoded, elapsed) {
		return end
	}

	f.last, f.sent = encoded, time.Now()

	return ""
}

func sendFrame(ctx context.Context, channel *webrtc.DataChannel, s selection, encoded []byte, elapsed time.Duration) bool {
	header, _ := json.Marshal(map[string]int{"generation": s.Generation, "screen": s.Index, "count": len(s.Layout), "size": len(encoded), "encode": int(elapsed.Microseconds())})
	if channel.SendText(string(header)) != nil {
		return false
	}

	for len(encoded) > 0 {
		n := min(len(encoded), chunkSize)
		if ctx.Err() != nil || channel.Send(encoded[:n]) != nil {
			return false
		}

		encoded = encoded[n:]
	}

	return true
}

func (f *output) sendVideo(ctx context.Context, channel *webrtc.DataChannel, view selection, encoded []byte, elapsed time.Duration, captured time.Time) string {
	if f.last == nil || time.Since(f.sent) >= time.Second {
		header := map[string]any{"codec": f.video.codec, "generation": view.Generation, "screen": view.Index, "count": len(view.Layout), "encode": int(elapsed.Microseconds()), "video": 1, "fps": f.video.fps}
		header["width"], header["height"] = f.size.pixels.X, f.size.pixels.Y
		header["limit"] = f.size.limit

		header["suggested"] = f.load.suggest(time.Now(), f.video.fps, f.size)
		if f.metrics != nil {
			report := f.metrics.report(time.Now())
			report["targetBps"] = int64(f.video.rate.bps)
			header["metrics"] = report
		}

		meta, _ := json.Marshal(header)
		if channel.SendText(string(meta)) != nil {
			return end
		}

		f.last, f.sent = encoded, time.Now()
	}

	if err := f.sender.send(ctx, f.video.tracks[view.Index], encoded, captured, elapsed, f.metrics); err != nil {
		return end
	}

	return ""
}
