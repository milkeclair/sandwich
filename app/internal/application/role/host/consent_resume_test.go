package host

import (
	"context"
	"testing"
)

func TestConsentReturnRequiresOriginalLogon(t *testing.T) {
	if waitNormalDesktop(t.Context(), func() (bool, bool) { return false, true }) {
		t.Fatal("別のログオンの通常デスクトップを引き継いだ")
	}

	if !waitNormalDesktop(t.Context(), func() (bool, bool) { return true, true }) {
		t.Fatal("同じ通常デスクトップを引き継げなかった")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if waitNormalDesktop(ctx, func() (bool, bool) { return true, true }) {
		t.Fatal("共有終了後に通常デスクトップへ戻った")
	}
}

func TestConsentReturnRejectsPriorCommands(t *testing.T) {
	next := coordinates{Screen: 1, Generation: 3}
	queue := make(chan command, 3)
	queue <- command{Kind: "consent-resumed", coordinates: coordinates{Screen: 1, Generation: 2}}
	queue <- command{Kind: "consent-resumed", coordinates: coordinates{Screen: 0, Generation: 3}}
	queue <- command{Kind: "consent-resumed", coordinates: next}

	if !waitResumeFrame(t.Context(), queue, next) || len(queue) != 0 {
		t.Fatal("別の画面か古い世代の描画通知を受け付けた")
	}

	var calls int
	handle := discardPriorCommands(next.Generation, func(command) string {
		calls++

		return ""
	})

	handle(command{Kind: "key", coordinates: coordinates{Generation: 2}})
	handle(command{Kind: "select", coordinates: coordinates{Generation: 2}})
	handle(command{Kind: "key", coordinates: next})

	if calls != 1 {
		t.Fatalf("復帰前の入力を破棄できなかった: %d", calls)
	}
}
