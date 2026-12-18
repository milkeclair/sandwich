package host

import (
	"context"
	"io"
	"testing"
)

const testID = "12345678-1234-1234-1234-123456789012"

func TestLocalPulse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := Session{id: testID, cancel: cancel, messages: make(chan message, 1)}
	s.Receive(`{"id":"`+testID+`","kind":"alive"}`, func(string) {})
	if len(s.messages) != 0 || ctx.Err() != nil {
		t.Fatal("ホスト自身の通知が接続の生存確認に使われた")
	}
}

func TestChannelLoss(t *testing.T) {
	if outcome(io.ErrUnexpectedEOF, false) != "lost" {
		t.Fatal("操作経路の予期しない終了を検出できません")
	}
}

func TestPulseTimeout(t *testing.T) {
	if outcome(context.Canceled, true) != "lost" {
		t.Fatal("応答期限切れで再接続されません")
	}
}

func TestExplicitStop(t *testing.T) {
	if outcome(context.Canceled, false) != "end" {
		t.Fatal("明示的な切断後に再接続されます")
	}
}
