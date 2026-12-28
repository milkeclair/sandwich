package host

import (
	"context"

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
	normal, pause := context.WithCancel(ctx)
	defer pause()

	switcher := &consentSwitch{pause: pause}
	apply := call.inputHandler(gate, switcher.desktopLost)

	if reason := s.activateInput(ctx, call, inputHooks{gate: gate, apply: apply}); reason != "" {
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
	screen.position = &coordinates{Generation: 1}
	round := normalDesktop{ctx: normal, switcher: switcher}

	return s.shareConsent(ctx, consentResume{consent: consent, stream: stream, screen: screen, call: call}, round)
}

type inputHooks struct {
	gate  *input.Gate
	apply func(input.Event)
}

func (s *Session) activateInput(ctx context.Context, call sharing, controls inputHooks) string {
	gate, apply := controls.gate, controls.apply
	apply(input.Event{Kind: allowInput})

	if ctx.Err() == nil {
		return s.activate(ctx, call.local, call.notify)
	}

	if reason := gate.BlockReason(); reason != "" {
		// 終了処理が始まる前に、操作端末へ権限の案内を送る。
		call.notify("blocked", reason)

		return reason
	}

	return end
}
