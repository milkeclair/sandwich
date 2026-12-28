package host

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type consentResume struct {
	consent *consoleagent.ShareConsent
	stream  streaming
	screen  showing
	call    sharing
}

const resumeUnavailable = "UAC 終了後の Windows デスクトップに戻れませんでした。"

func (s *Session) shareConsent(ctx context.Context, resume consentResume, normal context.Context, switcher *consentSwitch) string {
	stream := resume.stream
	defer func() {
		switcher.pause()
		stream.desk.gate.Stop()
	}()

	for ctx.Err() == nil {
		resume.screen.enableConsent = switcher.enable
		reason := s.show(normal, stream, resume.screen)
		gate := stream.desk.gate

		// 映像取得が入力監視より先に切り替えを検出する場合がある。
		if ctx.Err() == nil && switcher.ready.Load() && gate.CheckDesktop(resume.call.local) {
			switcher.desktopLost()
		}

		switcher.pause()
		gate.Stop()

		if !switcher.lost.Load() || ctx.Err() != nil {
			return reason
		}

		reason, ended := showConsent(ctx, resume.consent, stream)
		if !ended || !switcher.resume || ctx.Err() != nil {
			return reason
		}

		resume.screen.position.Generation++
		if !resume.prepare(ctx) {
			return resumeUnavailable
		}

		var pause context.CancelFunc
		normal, pause = context.WithCancel(ctx)
		switcher = &consentSwitch{pause: pause}
		switcher.enable(true)

		if !resume.rearm(ctx, switcher) {
			pause()

			return resumeUnavailable
		}
	}

	return end
}

func (change *consentSwitch) enable(resume bool) {
	change.ready.Store(true)
	change.resume = change.resume || resume
}

func (resume *consentResume) rearm(ctx context.Context, switcher *consentSwitch) bool {
	channel, err := resume.consent.OpenAdministrative()
	if err != nil || channel == nil {
		return false
	}

	stream := resume.stream
	gate := input.New()
	apply := resume.call.inputHandler(gate, switcher.desktopLost)
	apply(input.Event{Kind: "allow"})

	if !gate.ArmAdministrative(resume.call.local, channel, func() bool { return ctx.Err() == nil }) {
		_ = channel.Close()
		gate.Stop()

		return false
	}

	stream.desk.gate = gate
	stream.video.reset()
	resume.screen.apply = apply
	resume.screen.resumed = true

	return true
}

func (resume consentResume) prepare(parent context.Context) bool {
	const timeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	stream := resume.stream

	position := *resume.screen.position
	if position.Screen < 0 || position.Screen >= len(stream.screens) ||
		!waitNormalDesktop(ctx, resume.consent.DesktopReturn) ||
		!slices.Equal(stream.screens, stream.desk.screens()) {
		return false
	}

	snapshot := stream.video.thumbnail(ctx, stream.screens[position.Screen])

	same, normal := resume.consent.DesktopReturn()
	if !same || !normal || len(snapshot) == 0 || ctx.Err() != nil {
		return false
	}

	header, _ := json.Marshal(struct {
		Resume     int    `json:"consentResume"`
		Screen     int    `json:"screen"`
		Generation int    `json:"generation"`
		Image      []byte `json:"image"`
	}{Resume: 1, Screen: position.Screen, Generation: position.Generation, Image: snapshot})
	if stream.channel.SendText(string(header)) != nil || !waitResumeFrame(ctx, stream.incoming, position) {
		return false
	}

	same, normal = resume.consent.DesktopReturn()

	return same && normal && ctx.Err() == nil && slices.Equal(stream.screens, stream.desk.screens())
}

func waitNormalDesktop(ctx context.Context, desktop func() (same, normal bool)) bool {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for ctx.Err() == nil {
		same, normal := desktop()
		if !same {
			return false
		}

		if normal {
			return ctx.Err() == nil
		}

		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}

	return false
}

func waitResumeFrame(ctx context.Context, incoming <-chan command, position coordinates) bool {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return false
		case cmd, open := <-incoming:
			if !open {
				return false
			}

			if cmd.Kind == "consent-resumed" && cmd.Generation == position.Generation && cmd.Screen == position.Screen {
				return ctx.Err() == nil
			}
		}
	}

	return false
}

func discardPriorCommands(generation int, handle func(command) string) func(command) string {
	return func(cmd command) string {
		switch cmd.Kind {
		case "select", "shown", "reset", "move", "button", "key", "wheel":
			if cmd.Generation < generation {
				return ""
			}
		}

		return handle(cmd)
	}
}
