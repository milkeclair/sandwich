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
	x := listening(t)
	if !x.Receive([]byte(`{"type":"request"}`)) || !x.Send(`{"type":"offer"}`) || !x.Receive([]byte(`{"type":"answer"}`)) {
		t.Fatal("接続交渉に失敗")
	}
	if x.Retry() != 0 {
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
