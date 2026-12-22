package wailsapi

import "testing"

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
