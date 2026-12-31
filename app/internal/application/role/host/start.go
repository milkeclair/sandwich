package host

import (
	"context"
	"encoding/json"
)

type Callbacks struct {
	Start func(string) bool
	Reply func(string)
}

// Receive は端末内の画面からの記録設定、停止、Androidの共有開始を受け付ける。
func (s *Session) Receive(raw string, callbacks Callbacks) {
	var msg message
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &msg) != nil || len(msg.ID) != 36 {
		return
	}

	if msg.Kind == allowInput && callbacks.Start != nil {
		s.Begin(msg.ID, callbacks)

		return
	}

	if msg.Kind == "recordMoves" {
		s.mu.Lock()
		defer s.mu.Unlock()

		if s.cancel != nil && msg.ID == s.id {
			s.localMoves.Store(msg.Enabled)
		}

		return
	}

	if msg.Kind == "stop" {
		s.Disconnect(msg.ID)
	}
}

// Begin は共有開始直前の確認を通過した接続だけを開始する。
func (s *Session) Begin(local string, callbacks Callbacks) {
	s.mu.Lock()
	if s.stopped || len(local) != 36 || s.cancel != nil {
		s.mu.Unlock()

		return
	}

	if !callbacks.Start(local) {
		s.mu.Unlock()
		report(local, callbacks.Reply)(eventEnd, "接続の許可を確認できません。")

		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	answer := make(chan string, 1)
	s.id, s.cancel, s.answer = local, cancel, answer
	s.mu.Unlock()
	go s.run(ctx, sharing{cancel: cancel, local: local, answer: answer, notify: report(local, callbacks.Reply)})
}

// CancelPending は応答を受け取る前に仲介通信が切れたときだけ準備を中止する。
func (s *Session) CancelPending(local string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.id == local && s.lease == nil {
		s.interrupt()
	}
}
