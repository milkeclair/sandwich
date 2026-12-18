package host

import (
	"context"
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
