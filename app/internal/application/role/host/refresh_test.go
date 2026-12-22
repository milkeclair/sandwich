package host

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type refreshSource struct {
	source
	requests int
}

func (s *refreshSource) keyframe() { s.requests++ }

func TestOtherMonitor(t *testing.T) {
	screen := new(refreshSource)
	video := video{source: screen, requests: make([]atomic.Bool, 2)}
	video.requests[1].Store(true)
	video.refresh(0)

	if screen.requests != 0 {
		t.Fatal("表示対象以外の要求で映像が更新された")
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

		if screen.requests != 1 {
			t.Fatalf("連続要求に対する更新回数 = %d", screen.requests)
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

		if screen.requests != 2 {
			t.Fatal("再送要求に応答しなかった")
		}
	})
}

func TestPendingRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		screen := new(refreshSource)
		video := video{source: screen, requests: make([]atomic.Bool, 1)}
		video.requests[0].Store(true)
		video.refresh(0)
		time.Sleep(480 * time.Millisecond)
		video.requests[0].Store(true)
		video.refresh(0)
		time.Sleep(20 * time.Millisecond)
		video.refresh(0)

		if screen.requests != 2 {
			t.Fatal("間隔制限中に届いた映像の復旧要求が失われた")
		}
	})
}
