package host

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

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
	notifyViewer(stopNotice{send: func(value string) error { notice = value; return nil }, result: s.termination("end"), stopped: stopped})

	if notice != `{"stop":true,"expired":true}` {
		t.Fatalf("操作側への終了通知 %q", notice)
	}
}

func TestPeerExpiry(t *testing.T) {
	if got := outcome(disconnect{cause: errLease, expired: false}); got != "expired" {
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
	s.Receive(`{"kind":"allow","id":"`+testID+`"}`, Callbacks{Start: func(string) bool { return false }, Reply: func(raw string) { response = raw }})

	if s.Busy() || response == "" {
		t.Fatal("許可されていない開始要求を終了できない")
	}
}
