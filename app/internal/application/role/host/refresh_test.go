package host

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type refreshSource struct {
	source
	resets int
}

func (s *refreshSource) reset() { s.resets++ }

func TestOtherMonitor(t *testing.T) {
	screen := new(refreshSource)
	video := video{source: screen, requests: make([]atomic.Bool, 2)}
	video.requests[1].Store(true)
	video.refresh(0)
	if screen.resets != 0 {
		t.Fatal("表示対象以外の要求で映像が初期化された")
	}
}

func TestRefreshBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		screen := new(refreshSource)
		video := video{source: screen, requests: make([]atomic.Bool, 1)}
		video.requests[0].Store(true)
		video.refresh(0)
		time.Sleep(100 * time.Millisecond)
		video.requests[0].Store(true)
		video.refresh(0)
		if screen.resets != 1 {
			t.Fatalf("連続要求に対する更新回数 = %d", screen.resets)
		}
	})
}

func TestRefreshRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		screen := new(refreshSource)
		video := video{source: screen, requests: make([]atomic.Bool, 1)}
		video.requests[0].Store(true)
		video.refresh(0)
		time.Sleep(500 * time.Millisecond)
		video.requests[0].Store(true)
		video.refresh(0)
		if screen.resets != 2 {
			t.Fatal("再送要求に応答しなかった")
		}
	})
}
