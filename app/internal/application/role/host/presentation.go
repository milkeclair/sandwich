package host

import (
	"context"
	"encoding/json"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/pion/webrtc/v4"
)

type consentView struct {
	enableConsent func(bool)
	position      *coordinates
	resumed       bool
}

type showing struct {
	consentView
	apply  func(input.Event)
	local  string
	notify func(string, string)
}

func (s *Session) show(ctx context.Context, stream streaming, screen showing) string {
	deadline := time.NewTimer(connectTimeout)
	defer deadline.Stop()

	view := s.firstScreen(screen.local, initialView{screens: stream.screens, deadline: deadline, notify: screen.notify})
	if screen.position != nil {
		view.Index, view.Generation = screen.position.Screen, screen.position.Generation
		defer func() {
			screen.position.Screen, screen.position.Generation = view.Index, view.Generation
		}()
	}

	ticker := time.NewTicker(stream.video.interval)
	defer ticker.Stop()
	frames := output{
		moves: moveReport{gate: stream.desk.gate, local: localLog{enabled: s.localMoves.Load, notify: screen.notify}},
		video: stream.video,
		text:  sharingText{port: s.Clipboard, channel: stream.channel, notify: screen.notify},
	}
	defer frames.shareAudio(ctx, stream.sound)()
	frames.sender.estimate = stream.video.rate.estimate.Target
	defer frames.sender.stop()
	defer frames.stopTracking()
	defer frames.video.preview.close()

	target := controls{view: &view, screens: stream.desk.screens, apply: screen.apply}

	handle := frames.handle(ctx, target, frameOptions{channel: stream.channel, ticker: ticker, enableConsent: screen.enableConsent})
	if screen.resumed {
		handle = discardPriorCommands(view.Generation, handle)
	}

	return frames.drawFrames(ctx, presentation{loop: frameLoop{deadline: deadline.C, ticks: ticker.C, incoming: stream.incoming, handle: handle}, target: target, channel: stream.channel})
}

type presentation struct {
	loop    frameLoop
	target  controls
	channel *webrtc.DataChannel
}

func (frames *output) drawFrames(ctx context.Context, show presentation) string {
	loop, target, channel := show.loop, show.target, show.channel
	for {
		if reason := frames.awaitFrame(ctx, loop); reason != "" {
			return reason
		}

		frames.moves.poll(time.Now())

		if reason := frames.draw(ctx, frameTarget{channel: channel, view: *target.view, screens: target.screens}); reason != "" {
			return reason
		}
	}
}

func (call sharing) inputHandler(gate *input.Gate, desktopLost func() bool) func(input.Event) {
	seq := 0

	return func(e input.Event) {
		e.ID, e.Seq = call.local, seq
		seq++
		raw, _ := json.Marshal(e)
		gate.Receive(string(raw), func(reply string) {
			var result struct{ Enabled, DesktopLost bool }
			if json.Unmarshal([]byte(reply), &result) != nil {
				call.cancel()

				return
			}

			if !result.Enabled && (!result.DesktopLost || !desktopLost()) {
				call.cancel()
			}
		})
	}
}

type frameOptions struct {
	channel       *webrtc.DataChannel
	ticker        *time.Ticker
	enableConsent func(bool)
}

func (frames *output) handle(ctx context.Context, target controls, params frameOptions) func(command) string {
	return func(cmd command) string {
		if ctx.Err() != nil {
			return end
		}

		if frames.suspended(cmd, target) {
			return ""
		}

		if params.consent(cmd.Kind) {
			return ""
		}

		if cmd.Kind == "preview" || cmd.Kind == "discard" {
			frames.prepare(ctx, cmd, frameTarget{channel: params.channel, view: *target.view, screens: target.screens})

			return ""
		}

		if cmd.Kind == "rate" || cmd.Kind == "metrics" || cmd.Kind == "quality" {
			frames.configure(cmd, playback{view: *target.view, ticker: params.ticker})

			return ""
		}

		return frames.command(cmd, target)
	}
}

func (params frameOptions) consent(kind string) bool {
	if kind != "consent-ready" && kind != "consent-resume-ready" {
		return false
	}

	if params.enableConsent != nil {
		params.enableConsent(kind == "consent-resume-ready")
	}

	return true
}
