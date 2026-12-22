package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/application/session"
)

func connectedHost(t *testing.T) (*Devices, request) {
	t.Helper()
	host, req := approvedHost(t)
	if !host.StartHost(req.Exchange.Local) {
		t.Fatal("共有開始が拒否された")
	}
	host.comparison.verified = true
	if err := host.RegisterViewer(t.Context(), req.Exchange.Local); err != nil {
		t.Fatal(err)
	}
	req.Action = "retry"
	req.Exchange.Reason = "lost"
	return host, req
}

func nextRetry(t *testing.T, host *Devices, req request) *session.RetryPlan {
	t.Helper()
	var res result
	if err := host.dispatch(t.Context(), req, &res, true); err != nil {
		t.Fatal(err)
	}
	return res.Retry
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

func TestRetryRevoked(t *testing.T) {
	host, req := connectedHost(t)
	if err := host.store.Revoke(t.Context(), req.Device); err != nil {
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
	host, req := pendingHost(t, true)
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
	req.Action = "retry"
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
	if err := host.dispatch(t.Context(), request{Action: "begin"}, &result{}, true); err != nil {
		t.Fatal(err)
	}
	if nextRetry(t, host, req) == nil {
		t.Fatal("画面の起動で共有中の相手を忘れた")
	}
}
