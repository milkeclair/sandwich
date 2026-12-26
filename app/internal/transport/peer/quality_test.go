package peer

import (
	"testing"
	"time"

	"github.com/pion/interceptor/pkg/gcc"
)

func TestStaleFeedback(t *testing.T) {
	estimate, err := gcc.NewSendSideBWE(gcc.SendSideBWEInitialBitrate(maxBPS), gcc.SendSideBWEMaxBitrate(maxBPS))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = estimate.Close() }()
	link := Bandwidth{estimator: estimate}
	link.received.Store(time.Now().Add(-time.Minute).UnixMilli())

	if link.Target() != initialBPS {
		t.Fatal("通知が途切れた後も高速時の目標を使った")
	}
}

func TestResetFeedback(t *testing.T) {
	var link Bandwidth
	link.received.Store(time.Now().UnixMilli())
	link.selected(hostPair("192.168.1.1", "192.168.1.2"))

	if link.received.Load() != 0 {
		t.Fatal("経路を変更した後も以前の通知を利用した")
	}
}
