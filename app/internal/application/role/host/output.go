package host

import (
	"bytes"
	"context"
	"encoding/json"
	"runtime"
	"slices"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/pion/webrtc/v4"
)

const macOS = runtime.GOOS == "darwin"

const relativeMouse = macOS || runtime.GOOS == "linux" || (runtime.GOOS == "windows" && runtime.GOARCH == "amd64")

const fineWheel = relativeMouse || runtime.GOOS == "android"

type delivery struct {
	suspension
	cadence cadence
	cursor  cursorFeed
	text    sharingText
	last    []byte
	sent    time.Time
	pending bool
}

type tracking struct {
	moves   moveReport
	metrics *measurements
}

type output struct {
	tracking
	delivery
	size   resolution
	sender pacer
	video  *video
}

type frameTarget struct {
	channel *webrtc.DataChannel
	view    selection
	screens func() capture.Layout
}

type picture struct {
	encoded  []byte
	elapsed  time.Duration
	captured time.Time
}

func (f *output) draw(ctx context.Context, target frameTarget) string {
	if ctx.Err() != nil {
		return end
	}

	if !slices.Equal(target.view.Layout, target.screens()) {
		return "画面構成が変わりました。再接続してください。"
	}

	if f.paused.Load() {
		return ""
	}

	f.text.publish(target)
	f.publishPreview(ctx, target)

	if target.channel.BufferedAmount() > maxBuffer {
		if f.metrics != nil {
			f.metrics.buffered++
		}

		return ""
	}

	return f.drawNext(ctx, target)
}

func (f *output) drawNext(ctx context.Context, target frameTarget) string {
	frame, err := f.nextPicture(ctx, target.view)

	if err != nil || ctx.Err() != nil {
		return end
	}

	if frame.encoded == nil {
		return "画面取得または映像の圧縮に失敗しました。"
	}

	if len(frame.encoded) == 0 {
		// 変化のない画像を省いた周期は、回線や圧縮の遅れに含めない。
		if !f.sender.load.start.IsZero() {
			f.sender.load.idle++
		}

		return ""
	}

	return f.publish(ctx, target, frame)
}

func (f *output) publish(ctx context.Context, target frameTarget, frame picture) string {
	if len(f.video.tracks) > 0 {
		return f.sendVideo(ctx, target, frame)
	}

	if bytes.Equal(frame.encoded, f.last) && time.Since(f.sent) < time.Second {
		return ""
	}

	if !target.sendFrame(ctx, frame) {
		return end
	}

	f.last, f.sent = frame.encoded, time.Now()

	return ""
}

func (target frameTarget) sendFrame(ctx context.Context, frame picture) bool {
	channel, s := target.channel, target.view
	encoded, elapsed := frame.encoded, frame.elapsed

	header, _ := json.Marshal(map[string]any{"embeddedCursor": s.embeddedCursor(), "canPause": true, "keyPlatform": runtime.GOOS, "touchOnly": input.TouchOnly.Load(), "relativeMouse": relativeMouse, "cursorSync": s.cursorSupport(), "fineWheel": fineWheel, "edges": s.edges(), "generation": s.Generation, "screen": s.Index, "count": len(s.Layout), "size": len(encoded), "encode": int(elapsed.Microseconds())})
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

func (f *output) sendVideo(ctx context.Context, target frameTarget, frame picture) string {
	channel, view := target.channel, target.view
	encoded, elapsed, captured := frame.encoded, frame.elapsed, frame.captured

	if f.last == nil || time.Since(f.sent) >= time.Second {
		header := map[string]any{"embeddedCursor": view.embeddedCursor(), "canPause": true, "keyPlatform": runtime.GOOS, "touchOnly": input.TouchOnly.Load(), "relativeMouse": relativeMouse, "cursorSync": view.cursorSupport(), "fineWheel": fineWheel, "edges": view.edges(), "codec": f.video.codec, "generation": view.Generation, "screen": view.Index, "count": len(view.Layout), "encode": int(elapsed.Microseconds()), "video": 1, "fps": f.video.fps}
		header["route"] = f.video.rate.route
		header["preview"] = len(view.Layout) > 1
		header["width"], header["height"] = f.size.pixels.X, f.size.pixels.Y
		header["limit"] = f.size.limit

		header["suggested"] = f.sender.load.suggest(time.Now(), quality{fps: f.video.fps, size: f.size, bps: f.video.rate.bps})
		if f.metrics != nil {
			header["metrics"] = f.report()
		}

		meta, _ := json.Marshal(header)
		if channel.SendText(string(meta)) != nil {
			return end
		}

		f.last, f.sent = encoded, time.Now()
	}

	if f.video.rate.bps > 0 {
		f.sender.bps = int64(f.video.rate.bps)
	}

	if err := f.sender.send(ctx, videoFrame{stream: f.video.tracks[view.Index], encoded: encoded, captured: captured, elapsed: elapsed, metrics: f.metrics}); err != nil {
		return end
	}

	return ""
}

func (f *output) report() map[string]int64 {
	report := f.metrics.report(time.Now())
	f.moves.write(report)
	report["targetBps"] = int64(f.video.rate.bps)
	report["estimatedBps"] = int64(f.video.rate.estimate.Target())

	report["videoLimit"] = int64(f.size.limit)
	if f.video.codec == av1Codec && runtime.GOOS == "android" {
		const mediaCodec = 2
		report["av1Encoder"] = mediaCodec
	} else if f.video.codec == av1Codec {
		report["av1Encoder"] = 1
	} else {
		report["av1Encoder"] = 0
	}

	return report
}
