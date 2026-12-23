package session

import (
	"testing"
	"time"
)

func listening(t *testing.T) *Exchange {
	t.Helper()

	x := New(true)
	if !x.Receive([]byte(`{"type":"challenge"}`)) || !x.Send(`{"type":"proof"}`) || !x.Receive([]byte(`{"type":"ready"}`)) {
		t.Fatal("待機の準備に失敗")
	}

	return x
}

func TestRetry(t *testing.T) {
	if delay := listening(t).Retry(); delay != time.Second {
		t.Fatal(delay)
	}
}

func TestOffline(t *testing.T) {
	x := listening(t)
	x.Retry()

	if delay := x.Retry(); delay != 2*time.Second {
		t.Fatal(delay)
	}
}

func TestPending(t *testing.T) {
	x := listening(t)
	if !x.Receive([]byte(`{"type":"request"}`)) {
		t.Fatal("承認要求なし")
	}

	if x.Retry() != 0 {
		t.Fatal("承認中に待機を再開")
	}
}

func TestActive(t *testing.T) {
	flow := requested(t)
	exchangeKeys(t, peers{host: flow, viewer: introducedViewer(t)})

	if !flow.Send(`{"type":"offer"}`) || !flow.Receive([]byte(`{"type":"answer"}`)) {
		t.Fatal("接続交渉に失敗")
	}

	if flow.Retry() != 0 {
		t.Fatal("接続中に待機を再開")
	}
}

func TestPremature(t *testing.T) {
	if listening(t).Send(`{"type":"offer"}`) {
		t.Fatal("要求前の映像交渉を許可")
	}
}

func TestDuplicate(t *testing.T) {
	x := New(false)
	if !x.Receive([]byte(`{"type":"challenge"}`)) || !x.Send(`{"type":"proof"}`) || !x.Receive([]byte(`{"type":"owner"}`)) {
		t.Fatal("相手を受理できない")
	}

	if x.Receive([]byte(`{"type":"owner"}`)) {
		t.Fatal("相手の差し替えを許可")
	}
}

func TestThirdRetry(t *testing.T) {
	flow := listening(t)
	flow.Retry()
	flow.Retry()

	if delay := flow.Retry(); delay != 4*time.Second {
		t.Fatal(delay)
	}
}

func TestLongOutage(t *testing.T) {
	flow := listening(t)
	for attempt, seconds := range []int{1, 2, 4, 8, 16, 30, 60, 60, 60, 60, 60} {
		if delay := flow.Retry(); delay != time.Duration(seconds)*time.Second {
			t.Fatalf("%d回目の待ち時間: %v", attempt+1, delay)
		}
	}
}

func TestRetryReset(t *testing.T) {
	flow := listening(t)
	flow.Retry()
	flow.Retry()
	flow.Retry()

	if !flow.Receive([]byte(`{"type":"challenge"}`)) || !flow.Send(`{"type":"proof"}`) || !flow.Receive([]byte(`{"type":"ready"}`)) {
		t.Fatal("受付を再開できない")
	}

	if delay := flow.Retry(); delay != time.Second {
		t.Fatal(delay)
	}
}

func TestStartupRetry(t *testing.T) {
	if delay := New(true).Retry(); delay != time.Second {
		t.Fatal(delay)
	}
}

func TestViewerFailure(t *testing.T) {
	if delay := New(false).Retry(); delay != 0 {
		t.Fatal(delay)
	}
}

func TestEarlyLease(t *testing.T) {
	if listening(t).Receive([]byte(`{"type":"lease"}`)) {
		t.Fatal("待機中に有効期限が延長されました")
	}
}

func TestActiveLease(t *testing.T) {
	x := Exchange{phase: answered}
	if !x.Receive([]byte(`{"type":"lease"}`)) {
		t.Fatal("接続中に期限を延長できません")
	}
}
