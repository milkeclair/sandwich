package host

import (
	"context"
	"testing"
)

func TestInterrupt(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Interrupt()

	if ctx.Err() == nil {
		t.Fatal("共有の停止に画面からの追加通知が必要")
	}
}

func TestInterruptLoss(t *testing.T) {
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Interrupt()

	if got := s.termination("lost"); got != "end" {
		t.Fatalf("受信停止を通信断として通知した %q", got)
	}
}

func TestInterruptRevoked(t *testing.T) {
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Renew(false)
	s.Interrupt()

	if got := s.finish(cancel, "end"); got != "revoked" {
		t.Fatalf("受信停止で失効が消えた %q", got)
	}
}

func TestInterruptResume(t *testing.T) {
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Interrupt()
	s.finish(cancel, "end")
	var checked bool
	s.Receive(`{"kind":"allow","id":"`+testID+`"}`, Callbacks{Start: func(string) bool {
		checked = true

		return false
	}, Reply: func(string) {}})

	if !checked {
		t.Fatal("受信停止後に次の接続の許可を確認できない")
	}
}

func TestDisconnect(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Disconnect(testID)

	if ctx.Err() == nil {
		t.Fatal("指定した共有が継続している")
	}
}

func TestLateDisconnect(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := Session{id: testID, cancel: cancel}
	s.Disconnect("previous")

	if ctx.Err() != nil {
		t.Fatal("以前の切断要求で現在の共有が止まった")
	}
}

func TestRefusalUnlocked(t *testing.T) {
	var sharing Session
	sharing.Begin(testID, Callbacks{Start: func(string) bool { return false }, Reply: func(string) {
		if !sharing.mu.TryLock() {
			t.Fatal("再受付の通知中に共有状態を読み出せない")
		}

		sharing.mu.Unlock()
	}})
}
