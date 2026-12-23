package host

import (
	"context"
	"testing"
)

func waitingAnswer(t *testing.T) *Session {
	t.Helper()
	_, cancel := context.WithCancel(t.Context())
	s := &Session{id: testID, cancel: cancel, answer: make(chan string, 1)}
	t.Cleanup(func() { s.finish(cancel, "end") })

	return s
}

func TestAnswerFromWindow(t *testing.T) {
	s := waitingAnswer(t)
	s.Receive(`{"kind":"answer","id":"`+testID+`","sdp":"window"}`, Callbacks{Start: nil, Reply: func(string) {}})

	if len(s.answer) != 0 || s.lease != nil {
		t.Fatal("画面から渡された応答を採用した")
	}
}

func TestOtherAnswer(t *testing.T) {
	s := waitingAnswer(t)
	if s.Answer("12345678-1234-4234-8234-123456789099", "other") {
		t.Fatal("別の接続の応答を受理した")
	}
}

func TestDuplicateAnswer(t *testing.T) {
	s := waitingAnswer(t)
	if !s.Answer(testID, "first") || <-s.answer != "first" {
		t.Fatal("最初の応答が届かない")
	}

	if s.Answer(testID, "second") {
		t.Fatal("受け取り済みの応答を差し替えた")
	}
}

func TestStoppedAnswer(t *testing.T) {
	s := waitingAnswer(t)
	s.Receive(`{"kind":"stop","id":"`+testID+`"}`, Callbacks{Start: nil, Reply: func(string) {}})

	if s.Answer(testID, "late") {
		t.Fatal("停止済みの接続に応答が届いた")
	}
}
