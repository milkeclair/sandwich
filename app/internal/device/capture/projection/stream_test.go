package projection

import (
	"testing"
	"testing/synctest"
)

func prepared(t *testing.T) *Stream {
	t.Helper()
	s := new(Stream)
	if !s.Prepare(1280, 800) {
		t.Fatal("画面の登録に失敗")
	}
	return s
}

func TestBeforeStart(t *testing.T) {
	stream := prepared(t)
	if stream.Publish([]byte{0}, 0) {
		t.Fatal("接続前に映像を受理")
	}
}

func TestRevoked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := prepared(t)
		done := make(chan bool, 1)
		go func() { done <- stream.Start(t.Context()) }()
		synctest.Wait()
		stream.Stop()
		if <-done {
			t.Fatal("許可取り消し後に開始")
		}
	})
}

func TestFrameOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := prepared(t)
		done := make(chan bool, 1)
		go func() { done <- stream.Start(t.Context()) }()
		synctest.Wait()
		if !stream.Publish([]byte{0}, 0) || !<-done {
			t.Fatal("最初の映像を取得できなかった")
		}
		d := stream.Screens()[0]
		if packet, _ := stream.Next(d); len(packet) != 1 {
			t.Fatal("最初の映像が消えた")
		}
		if packet, _ := stream.Next(d); packet == nil || len(packet) != 0 {
			t.Fatal("同じ映像を再送")
		}
	})
}

func TestDeltaFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := prepared(t)
		defer stream.Stop()
		go stream.Start(t.Context())
		synctest.Wait()
		if stream.Publish([]byte{1}, 0) {
			t.Fatal("差分から再生開始")
		}
	})
}

func TestRequestBeforeStart(t *testing.T) {
	stream := prepared(t)
	defer stream.Stop()
	stream.RequestKeyframe()
	if stream.TakeRequest() {
		t.Fatal("開始前の更新要求を受理した")
	}
}

func TestPendingRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := prepared(t)
		defer stream.Stop()
		go stream.Start(t.Context())
		synctest.Wait()
		stream.RequestKeyframe()
		stream.RequestKeyframe()
		if !stream.TakeRequest() || stream.TakeRequest() {
			t.Fatal("更新要求が1回にまとまっていない")
		}
	})
}

func TestClearRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := prepared(t)
		go stream.Start(t.Context())
		synctest.Wait()
		stream.RequestKeyframe()
		stream.Stop()
		if stream.TakeRequest() {
			t.Fatal("停止後に更新要求が残っている")
		}
	})
}
