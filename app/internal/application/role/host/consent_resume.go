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

func (s *Session) resumeConsent(ctx context.Context, resume consentResume) string {
	if !resume.prepare(ctx) {
		return resumeUnavailable
	}

	stream, screen := resume.stream, resume.screen
	gate := stream.desk.gate
	screen.enableConsent = nil
	screen.resumed = true
	screen.apply = resume.call.inputHandler(gate, func() bool { return false })
	screen.apply(input.Event{Kind: "allow"})
	if ctx.Err() != nil {
		return end
	}

	stream.video.reset()
	return s.show(ctx, stream, screen)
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
