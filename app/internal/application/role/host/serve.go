package host

import (
	"context"
	"encoding/json"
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
			frames.configure(cmd, playback{view: view, ticker: ticker})

			return ""
		}

		return frames.control(cmd, &view, desk, apply)
	}
	for {
		if reason := frames.awaitFrame(ctx, frameLoop{deadline: deadline.C, ticks: ticker.C, incoming: incoming, handle: handle}); reason != "" {
			return reason
		}

		if reason := frames.draw(ctx, frameTarget{channel: channel, view: view, screens: desk.screens}); reason != "" {
			return reason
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
