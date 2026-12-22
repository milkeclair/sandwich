package signaling

import (
	"encoding/json"
	"slices"
	"sync"
)

type pendingEvents struct {
	mu      sync.Mutex
	pending []event
	id      string
	reply   func(string)
}

func (s *pendingEvents) notify(kind, payload string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg := event{Kind: kind, Data: payload}
	if s.reply != nil {
		s.send(msg)

		return
	}

	// 次の試行や切断後に、以前の受付や期限切れの着信を画面に復元しない。
	switch kind {
	case "open", "retry", closeType:
		s.pending = nil
	}

	s.pending = append(s.pending, msg)
}

func (s *pendingEvents) attach(id string, reply func(string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.id = id

	s.reply = reply
	for _, msg := range s.pending {
		s.send(msg)
	}

	s.pending = nil
}

func (s *pendingEvents) send(msg event) {
	msg.ID = s.id
	payload, _ := json.Marshal(msg)
	s.reply(string(payload))
}

// 仲介通信だけが先に終わった場合、画面は共有開始と切断の両方を順に受け取る。
func (s *pendingEvents) keepSharing(reason string) bool {
	if reason != reasonEnded && reason != reasonFailed && reason != reasonUnavailable {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started() {
		return false
	}

	s.pending = append(s.pending, event{Kind: closeType, Data: reason})

	return true
}

func (s *pendingEvents) sharing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.started()
}

func (s *pendingEvents) started() bool {
	return slices.ContainsFunc(s.pending, func(msg event) bool { return msg.Kind == "starting" })
}
