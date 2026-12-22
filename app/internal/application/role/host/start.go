package host

import (
	"context"
	"encoding/json"
)

// Receive は画面からの停止とAndroidのOS許可後の開始を受け付ける。
func (s *Session) Receive(raw string, start func(string) bool, reply func(string)) {
	var msg message
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &msg) != nil || len(msg.ID) != 36 {
		return
	}
	if msg.Kind == "allow" && start != nil {
		s.Begin(msg.ID, start, reply)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if msg.Kind == "stop" && s.id == msg.ID {
		s.interrupt()
	}
}

// Begin は共有開始直前の確認を通過した接続だけを開始する。
func (s *Session) Begin(local string, start func(string) bool, reply func(string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || len(local) != 36 || s.cancel != nil {
		return
	}
	if !start(local) {
		report(local, reply)("end", "接続の許可を確認できません。")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.id, s.cancel, s.answer = local, cancel, make(chan string, 1)
	go s.run(ctx, cancel, local, s.answer, reply)
}

// CancelPending は応答を受け取る前に仲介通信が切れたときだけ準備を中止する。
func (s *Session) CancelPending(local string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.id == local && s.lease == nil {
		s.interrupt()
	}
}
