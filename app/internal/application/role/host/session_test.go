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

func TestExpiredLease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		s := Session{id: testID, cancel: cancel, answer: make(chan string, 1)}
		if !s.Answer(testID, "sdp") {
			t.Fatal("応答を受理できない")
		}

		time.Sleep(leaseDuration + time.Second)

		if ctx.Err() == nil {
			t.Fatal("有効性を確認できない共有が継続しました")
		}
	})
}

func TestRenewedLease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		host := Session{id: testID, cancel: cancel, answer: make(chan string, 1)}
		defer host.finish(cancel, "end")

		if !host.Answer(testID, "sdp") {
			t.Fatal("応答を受理できない")
		}

		time.Sleep(time.Minute)
		host.Renew(true)
		time.Sleep(time.Minute + time.Second)

		if ctx.Err() != nil {
			t.Fatal("有効性を確認した共有が停止しました")
		}
	})
}

func TestRevokedLease(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Renew(false)

	if ctx.Err() == nil {
		t.Fatal("失効後も共有が継続しました")
	}
}

func TestRevokedResult(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Renew(false)

	if got := s.finish(cancel, "end"); got != "revoked" {
		t.Fatalf("失効後の終了理由 %q", got)
	}
}

func TestExpiredResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, cancel := context.WithCancel(context.Background())
		defer cancel()

		sharing := Session{id: testID, cancel: cancel, answer: make(chan string, 1)}
		if !sharing.Answer(testID, "sdp") {
			t.Fatal("応答を受理できない")
		}

		time.Sleep(leaseDuration + time.Second)

		if got := sharing.finish(cancel, "end"); got != "expired" {
			t.Fatalf("期限切れ後の終了理由 %q", got)
		}
	})
}

func TestRevokedNotice(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := Session{cancel: cancel}
	s.Renew(false)
	stopped := make(chan struct{})
	close(stopped)
	var notice string
	notifyViewer(func(value string) error { notice = value; return nil }, s.termination("end"), stopped)

	if notice != `{"stop":true,"expired":true}` {
		t.Fatalf("操作側への終了通知 %q", notice)
	}
}

func TestPeerExpiry(t *testing.T) {
	if got := outcome(errLease, false); got != "expired" {
		t.Fatalf("相手の登録確認が切れたときの終了理由 %q", got)
	}
}

func TestViewerRevocation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	sharing := Session{id: testID, cancel: cancel}
	sharing.ViewerRevoked()

	if ctx.Err() == nil {
		t.Fatal("操作端末の失効後も共有が継続しました")
	}

	if got := sharing.finish(cancel, "lost"); got != "viewer_revoked" {
		t.Fatalf("操作端末の失効後の終了理由 %q", got)
	}
}

func TestRefuseStart(t *testing.T) {
	var s Session
	var response string
	s.Receive(`{"kind":"allow","id":"`+testID+`"}`, func(string) bool { return false }, func(raw string) { response = raw })

	if s.Busy() || response == "" {
		t.Fatal("許可されていない開始要求を終了できない")
	}
}
