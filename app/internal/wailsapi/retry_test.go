package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

func connectedHost(t *testing.T) (*Devices, request) {
	t.Helper()
	host, req := waitingDisplay(t)
	host.Displayed(req.Exchange.Local)

	return host, req
}

func waitingDisplay(t *testing.T) (*Devices, request) {
	t.Helper()

	host, req := approvedHost(t)
	if !host.StartHost(req.Exchange.Local) {
		t.Fatal("共有開始が拒否された")
	}

	host.connection.comparison.proof.verified = true
	if err := host.RegisterViewer(t.Context(), req.Exchange.Local); err != nil {
		t.Fatal(err)
	}

	req.Action = "retry"
	req.Exchange.Reason = "lost"

	return host, req
}

func nextRetry(t *testing.T, host *Devices, req request) *session.RetryPlan {
	t.Helper()

	var reply result
	if err := host.dispatch(t.Context(), operation{req: req, reply: &reply, busy: true}); err != nil {
		t.Fatal(err)
	}

	return reply.Retry
}

func TestRetryLimit(t *testing.T) {
	host, req := connectedHost(t)
	if plan := nextRetry(t, host, req); plan == nil || plan.Seconds != 1 {
		t.Fatal(plan)
	}

	req.Exchange.Reason = "busy"
	if plan := nextRetry(t, host, req); plan == nil || plan.Seconds != 2 {
		t.Fatal(plan)
	}

	req.Exchange.Reason = "disconnected"
	if plan := nextRetry(t, host, req); plan == nil || plan.Seconds != 4 {
		t.Fatal(plan)
	}

	if nextRetry(t, host, req) != nil {
		t.Fatal("4回目を予約した")
	}
}

func TestStaleRetry(t *testing.T) {
	host, req := connectedHost(t)
	stale := req

	stale.Exchange.Local = viewerNonce
	if nextRetry(t, host, stale) != nil {
		t.Fatal("同じ端末の古い接続から再試行を予約した")
	}
}

func TestStaleCancellation(t *testing.T) {
	host, req := connectedHost(t)
	stale := req
	stale.Exchange.Local = viewerNonce
	stale.Exchange.Reason = "ended"
	nextRetry(t, host, stale)

	if plan := nextRetry(t, host, req); plan == nil || plan.Attempt != 1 {
		t.Fatal("古い接続の終了で現在の再試行を取り消した")
	}
}

func TestRetryRevoked(t *testing.T) {
	host, req := connectedHost(t)
	if err := host.profile.store.Revoke(t.Context(), req.Device); err != nil {
		t.Fatal(err)
	}

	if nextRetry(t, host, req) != nil {
		t.Fatal("解除した端末に再接続した")
	}
}

func TestRetryRejected(t *testing.T) {
	host, req := connectedHost(t)

	req.Exchange.Reason = "rejected"
	if nextRetry(t, host, req) != nil {
		t.Fatal("拒否された接続を再試行した")
	}
}

func TestRetryCancelled(t *testing.T) {
	host, req := connectedHost(t)
	req.Exchange.Reason = "ended"
	nextRetry(t, host, req)

	req.Exchange.Reason = "lost"
	if nextRetry(t, host, req) != nil {
		t.Fatal("手動切断後の通信断で再接続した")
	}
}

func TestRetryBeforeStart(t *testing.T) {
	host, req := pendingHost(hostSetup{test: t, automatic: true})
	req.Action = "retry"

	req.Exchange.Reason = "failed"
	if nextRetry(t, host, req) != nil {
		t.Fatal("初回の失敗で再接続した")
	}
}

func TestRetryReset(t *testing.T) {
	host, req := connectedHost(t)
	nextRetry(t, host, req)

	if err := host.RegisterViewer(t.Context(), req.Exchange.Local); err != nil {
		t.Fatal(err)
	}

	host.Displayed(req.Exchange.Local)

	if plan := nextRetry(t, host, req); plan == nil || plan.Attempt != 1 {
		t.Fatal(plan)
	}
}

func TestRetryBinding(t *testing.T) {
	host, req := connectedHost(t)

	req.Device.Binding = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if nextRetry(t, host, req) != nil {
		t.Fatal("再登録後の別の相手に再接続した")
	}
}

func TestRetryAtStartup(t *testing.T) {
	host, req := connectedHost(t)
	if err := host.dispatch(t.Context(), operation{req: request{Action: "begin"}, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	if nextRetry(t, host, req) == nil {
		t.Fatal("画面の起動で共有中の相手を忘れた")
	}
}

func TestBeforeDisplay(t *testing.T) {
	host, req := waitingDisplay(t)
	if nextRetry(t, host, req) != nil {
		t.Fatal("初回表示の前に再接続を予約した")
	}
}

func TestPendingRetryCount(t *testing.T) {
	host, req := connectedHost(t)
	nextRetry(t, host, req)

	if err := host.RegisterViewer(t.Context(), req.Exchange.Local); err != nil {
		t.Fatal(err)
	}

	if plan := nextRetry(t, host, req); plan == nil || plan.Attempt != 2 {
		t.Fatalf("初回描画待ちで回数が戻った %+v", plan)
	}
}

func TestPendingLimit(t *testing.T) {
	host, req := connectedHost(t)
	nextRetry(t, host, req)
	nextRetry(t, host, req)
	nextRetry(t, host, req)

	if err := host.RegisterViewer(t.Context(), req.Exchange.Local); err != nil {
		t.Fatal(err)
	}

	host.Displayed(viewerNonce)

	if nextRetry(t, host, req) != nil {
		t.Fatal("別の接続の表示通知で4回目を予約した")
	}
}

func TestRepeatedDisplay(t *testing.T) {
	host, req := connectedHost(t)
	nextRetry(t, host, req)
	host.Displayed(req.Exchange.Local)

	if plan := nextRetry(t, host, req); plan == nil || plan.Attempt != 2 {
		t.Fatal("重複通知で回数が戻った", plan)
	}
}
