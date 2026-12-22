package host

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/pion/webrtc/v4"
)

const end = "操作を終了しました。"

func (s *Session) serve(ctx context.Context, cancel context.CancelFunc, sessionID string, sound *webrtc.TrackLocalStaticSample, channel *webrtc.DataChannel, incoming <-chan command, screens capture.Layout, notify func(string, string), video *video, desk desktop) string {
	gate := desk.gate
	defer gate.Stop()
	apply := inputHandler(gate, sessionID, cancel)
	apply(input.Event{Kind: "allow"})

	if ctx.Err() != nil {
		if reason := gate.BlockReason(); reason != "" {
			// 後片付けの間に操作側が仲介接続を閉じると、最後の通知が届く前に画面が戻る。
			notify("blocked", reason)
			return reason
		}
		return end
	}
	if reason := s.activate(ctx, sessionID, notify); reason != "" {
		return reason
	}
	if s.Sharing != nil {
		defer s.Sharing("")
	}
	deadline := time.NewTimer(connectTimeout)
	defer deadline.Stop()
	view := s.firstScreen(sessionID, screens, deadline, notify)
	stopAudio := shareAudio(ctx, sound)
	defer stopAudio()
	ticker := time.NewTicker(video.interval)
	defer ticker.Stop()
	frames := output{video: video}
	defer frames.sender.stop()
	handle := func(cmd command) string {
		if ctx.Err() != nil {
			return end
		}
		if cmd.Kind == "rate" || cmd.Kind == "metrics" {
			frames.configure(cmd, view, ticker)
			return ""
		}
		return frames.control(cmd, &view, desk, apply)
	}
	for {
		select {
		case <-ctx.Done():
			return end
		case <-deadline.C:
			return "操作側で最初の画面の表示を確認できませんでした。"
		case cmd := <-incoming:
			if reason := handle(cmd); reason != "" {
				return reason
			}
		case <-frames.sender.wait:
			if ctx.Err() != nil || frames.sender.flush() != nil {
				return end
			}
		case <-ticker.C:
			if reason := beforeFrame(incoming, handle); reason != "" {
				return reason
			}
			if reason := frames.draw(ctx, channel, view, desk); reason != "" {
				return reason
			}
		}
	}
}

func inputHandler(gate *input.Gate, sessionID string, cancel context.CancelFunc) func(input.Event) {
	seq := 0
	return func(e input.Event) {
		e.ID, e.Seq = sessionID, seq
		seq++
		raw, _ := json.Marshal(e)
		gate.Receive(string(raw), func(reply string) {
			var result struct{ Enabled bool }
			if json.Unmarshal([]byte(reply), &result) != nil || !result.Enabled {
				cancel()
			}
		})
	}
}

func beforeFrame(incoming <-chan command, handle func(command) string) string {
	// 新着分まで待つと、マウスを動かし続ける間に描画が止まる。
	for range len(incoming) {
		if reason := handle(<-incoming); reason != "" {
			return reason
		}
	}
	return ""
}

type output struct {
	sender  pacer
	load    pressure
	size    resolution
	video   *video
	metrics *measurements
	last    []byte
	sent    time.Time
}

func (f *output) draw(ctx context.Context, channel *webrtc.DataChannel, view selection, desk desktop) string {
	if ctx.Err() != nil {
		return end
	}
	screens := view.Layout
	if !slices.Equal(screens, desk.screens()) {
		return "画面構成が変わりました。再接続してください。"
	}
	if f.sender.wait != nil || channel.BufferedAmount() > maxBuffer {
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
	data, elapsed := f.video.snapshot(screens[view.Index], f.video.fps, f.video.rate.bps, &f.size, timing)
	if ctx.Err() != nil {
		return end
	}
	if data == nil {
		return "画面取得または映像の圧縮に失敗しました。"
	}
	if len(data) == 0 {
		return ""
	}
	if len(f.video.tracks) > 0 {
		reason := f.sendVideo(channel, view, data, elapsed, started)
		f.load.record(time.Since(started))
		return reason
	}
	if bytes.Equal(data, f.last) && time.Since(f.sent) < time.Second {
		return ""
	}
	if !sendFrame(ctx, channel, view, data, elapsed) {
		return end
	}
	f.last, f.sent = data, time.Now()
	return ""
}

func sendFrame(ctx context.Context, channel *webrtc.DataChannel, s selection, data []byte, elapsed time.Duration) bool {
	header, _ := json.Marshal(map[string]int{"generation": s.Generation, "screen": s.Index, "count": len(s.Layout), "size": len(data), "encode": int(elapsed.Microseconds())})
	if channel.SendText(string(header)) != nil {
		return false
	}
	for len(data) > 0 {
		n := min(len(data), chunkSize)
		if ctx.Err() != nil || channel.Send(data[:n]) != nil {
			return false
		}
		data = data[n:]
	}
	return true
}

func (f *output) sendVideo(channel *webrtc.DataChannel, view selection, data []byte, elapsed time.Duration, captured time.Time) string {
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
		f.last, f.sent = data, time.Now()
	}
	if err := f.sender.send(f.video.tracks[view.Index], data, captured, elapsed, f.metrics); err != nil {
		return end
	}
	return ""
}
