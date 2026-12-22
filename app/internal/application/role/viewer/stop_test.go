package viewer

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestStopReply(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		call := stream{stopping: true, stopped: make(chan struct{})}
		time.AfterFunc(20*time.Millisecond, func() { close(call.stopped) })
		start := time.Now()
		call.waitStop()

		if time.Since(start) != 20*time.Millisecond {
			t.Fatal("相手の応答まで終了を待てません")
		}
	})
}

func TestStopDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		call := stream{stopping: true, stopped: make(chan struct{})}
		start := time.Now()
		call.waitStop()

		if time.Since(start) != stopTimeout {
			t.Fatal("応答がないときの終了期限が正しくありません")
		}
	})
}

func TestCloseOnLoss(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		call := stream{stopped: make(chan struct{})}
		start := time.Now()
		call.waitStop()

		if !time.Now().Equal(start) {
			t.Fatal("通信断の処理で終了通知を待っています")
		}
	})
}
