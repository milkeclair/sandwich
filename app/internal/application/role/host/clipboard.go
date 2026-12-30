package host

import (
	"encoding/json"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/clipboard"
	"github.com/pion/webrtc/v4"
)

const clipKind = "clipboard"

type sharingText struct {
	port    clipboard.Port
	channel *webrtc.DataChannel
	notify  func(string, string)
	mirror  *clipboard.Mirror
	next    time.Time
}

func (s *sharingText) begin() {
	if s.port == nil || s.mirror != nil {
		return
	}

	s.mirror = clipboard.Start(s.port)

	message := `{"clipboard":"start"}`
	if _, ok := s.port.(clipboard.Inbox); ok {
		message = `{"clipboard":"start","sendOnly":true}`
	}

	if s.channel.SendText(message) != nil {
		s.mirror = nil

		return
	}

	if s.notify != nil {
		s.notify(clipKind, "")
	}
}

func (s *sharingText) publish(target frameTarget) {
	if s.mirror == nil || !target.view.shown || time.Now().Before(s.next) || target.channel.BufferedAmount() > maxBuffer/4 {
		return
	}

	const interval = 200 * time.Millisecond

	s.next = time.Now().Add(interval)
	if encoded := s.mirror.Changes(); encoded != "" {
		raw, _ := json.Marshal(map[string]string{"clipboard": "text", "value": encoded})
		_ = target.channel.SendText(string(raw))
	}
}

func (f *output) command(cmd command, target controls) string {
	if cmd.Kind == clipKind {
		if target.view.shown && target.view.Generation == cmd.Generation && f.text.mirror != nil {
			f.text.mirror.Receive(cmd.Value)
		}

		return ""
	}

	initial := cmd.Kind == shownInput && !target.view.shown

	reason := f.control(cmd, target)
	if initial && target.view.shown && reason == "" {
		if target.view.cursorSupport() && cmd.CursorSync && f.text.channel != nil {
			f.cursor.start(*target.view, f.text.channel)
		}

		if cmd.Sync {
			f.text.begin()
		}
	}

	return reason
}

func parseCommand(raw []byte, cmd *command) bool {
	const normal = 512

	const maximum = 12 << 10
	if len(raw) > maximum || json.Unmarshal(raw, cmd) != nil {
		return false
	}

	return len(raw) <= normal || cmd.Kind == clipKind
}
