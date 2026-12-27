package host

import (
	"context"
	"encoding/json"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/pion/webrtc/v4"
)

const end = "操作を終了しました。"

type display struct {
	desk    *desktop
	screens capture.Layout
}
type mediaTracks struct {
	sound   *webrtc.TrackLocalStaticSample
	channel *webrtc.DataChannel
	video   *video
}
type broadcast struct {
	display
	mediaTracks
	conn *webrtc.PeerConnection
}

func (s *Session) stream(ctx context.Context, call sharing, stream broadcast) ending {
	ctx, interrupt := context.WithCancelCause(ctx)
	defer interrupt(nil)

	events := listen(controlPath{conn: stream.conn, channel: stream.channel, waiting: s.Handoff != nil}, interrupt)

	reason := s.negotiate(ctx, call.local, handshake{conn: stream.conn, opened: events.opened, answer: call.answer})
	if reason != "" {
		return ending{kind: eventEnd, reason: reason}
	}

	// 操作経路を開いた後は、画面の準備に失敗した場合も終了を伝えて再試行を止める。
	if reason = s.activateDesktop(ctx, call.local, &stream); reason == "" {
		events.enable()
		reason = s.serve(ctx, call, streaming{mediaTracks: stream.mediaTracks, display: stream.display, incoming: events.incoming})
	}

	// 操作経路が先に閉じた場合、PeerConnection はまだ connected のことがある。
	result := s.termination(outcome(disconnect{cause: context.Cause(ctx), expired: stream.desk.gate.TimedOut()}))
	notifyViewer(stopNotice{send: stream.channel.SendText, result: result, stopped: events.stopped})

	return ending{kind: result, reason: reason}
}

func (s *Session) activateDesktop(ctx context.Context, local string, stream *broadcast) string {
	screen := &stream.display

	if s.Handoff != nil {
		if len(stream.video.tracks) == 0 {
			return "通常共有の映像が準備できませんでした。"
		}

		if err := s.Handoff(ctx, local); err != nil {
			return "Windows のデスクトップを引き継げませんでした。"
		}

		screens := screen.desk.screens()
		if len(screens) == 0 {
			return "モニターを取得できません。"
		}

		// 移行前に確立したトラック数を超える画面には、この接続で切り替えない。
		screen.screens = screens[:min(len(screens), len(screen.screens))]
	}

	if err := stream.video.selectEncoder(screen.screens); err != nil {
		return "映像方式を設定できませんでした。"
	}

	return screen.desk.activate(ctx, screen.screens)
}

type streaming struct {
	mediaTracks
	display
	incoming <-chan command
}

func (s *Session) serve(ctx context.Context, call sharing, stream streaming) string {
	gate := stream.desk.gate
	defer gate.Stop()
	normal, stopNormal := context.WithCancel(ctx)
	defer stopNormal()
	switcher := consentSwitch{pause: stopNormal}
	apply := call.inputHandler(gate, switcher.desktopLost)
	apply(input.Event{Kind: "allow"})

	if ctx.Err() != nil {
		if reason := gate.BlockReason(); reason != "" {
			// 後片付けの間に操作側が仲介接続を閉じると、最後の通知が届く前に画面が戻る。
			call.notify("blocked", reason)

			return reason
		}

		return end
	}

	if reason := s.activate(ctx, call.local, call.notify); reason != "" {
		return reason
	}

	var consent *consoleagent.ShareConsent
	if s.Administrative != nil {
		consent = s.Administrative(ctx, call.local, gate)
	}

	if s.Sharing != nil {
		defer s.Sharing("")
	}

	screen := showing{apply: apply, local: call.local, notify: call.notify}
	if consent == nil {
		return s.show(normal, stream, screen)
	}

	defer consent.Close()
	screen.enableConsent = func(resume bool) {
		switcher.ready.Store(true)
		switcher.resume = switcher.resume || resume
	}
	position := coordinates{Generation: 1}
	screen.position = &position
	reason := s.show(normal, stream, screen)
	// 映像取得が入力監視より先にデスクトップの切り替えを検出する場合がある。
	if ctx.Err() == nil && switcher.ready.Load() && gate.CheckDesktop(call.local) {
		switcher.desktopLost()
	}

	if !switcher.lost.Load() || ctx.Err() != nil {
		return reason
	}

	reason, ended := showConsent(ctx, consent, stream)
	if !ended || !switcher.resume || ctx.Err() != nil {
		return reason
	}

	consent.Close()
	position.Generation++
	return s.resumeConsent(ctx, consentResume{consent: consent, stream: stream, screen: screen, call: call})
}

type showing struct {
	apply         func(input.Event)
	local         string
	notify        func(string, string)
	enableConsent func(bool)
	position      *coordinates
	resumed       bool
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
	defer shareAudio(ctx, stream.sound)()
	ticker := time.NewTicker(stream.video.interval)
	defer ticker.Stop()
	frames := output{
		video: stream.video,
		text:  sharingText{port: s.Clipboard, channel: stream.channel, notify: screen.notify},
	}
	frames.sender.estimate = stream.video.rate.estimate.Target
	defer frames.sender.stop()
	defer frames.video.preview.close()

	target := controls{view: &view, screens: stream.desk.screens, apply: screen.apply}
	handle := frames.handle(ctx, target, frameOptions{channel: stream.channel, ticker: ticker, enableConsent: screen.enableConsent})
	if screen.resumed {
		handle = discardPriorCommands(view.Generation, handle)
	}

	for {
		if reason := frames.awaitFrame(ctx, frameLoop{deadline: deadline.C, ticks: ticker.C, incoming: stream.incoming, handle: handle}); reason != "" {
			return reason
		}

		if reason := frames.draw(ctx, frameTarget{channel: stream.channel, view: view, screens: stream.desk.screens}); reason != "" {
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

			if !result.Enabled && !(result.DesktopLost && desktopLost()) {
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

		if cmd.Kind == "consent-ready" || cmd.Kind == "consent-resume-ready" {
			if params.enableConsent != nil {
				params.enableConsent(cmd.Kind == "consent-resume-ready")
			}
			return ""
		}

		if cmd.Kind == "preview" || cmd.Kind == "discard" {
			frames.prepare(ctx, cmd, frameTarget{channel: params.channel, view: *target.view, screens: target.screens})

			return ""
		}

		if cmd.Kind == "rate" || cmd.Kind == "metrics" {
			frames.configure(cmd, playback{view: *target.view, ticker: params.ticker})

			return ""
		}

		return frames.command(cmd, target)
	}
}
