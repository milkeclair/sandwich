package host

import (
	"context"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

const testID = "12345678-1234-1234-1234-123456789012"

func TestLocalPulse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := Session{id: testID, cancel: cancel, answer: make(chan string, 1)}
	s.Receive(`{"id":"`+testID+`","kind":"alive"}`, nil, func(string) {})

	if len(s.answer) != 0 || ctx.Err() != nil {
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

func TestStopDelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stopped := make(chan struct{})
		done := make(chan struct{})
		go func() {
			notifyViewer(func(string) error { return nil }, "end", stopped)
			close(done)
		}()
		synctest.Wait()

		select {
		case <-done:
			t.Fatal("終了通知が届く前に通信を閉じました")
		default:
		}

		close(stopped)
		synctest.Wait()

		select {
		case <-done:
		default:
			t.Fatal("相手が終了した後も待ち続けています")
		}
	})
}

func TestStopTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		notifyViewer(func(string) error { return nil }, "end", make(chan struct{}))

		if time.Since(start) != stopTimeout {
			t.Fatal("応答がない相手の待機期限が正しくありません")
		}
	})
}

func TestLostDelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		notifyViewer(func(string) error { return nil }, "lost", make(chan struct{}))

		if !time.Now().Equal(start) {
			t.Fatal("通信断でも相手の応答を待っています")
		}
	})
}
