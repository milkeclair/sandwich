package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestViewerPulse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var pulse heartbeat
		calls := 0
		send := func() { calls++ }
		pulse.set(true, send)
		defer pulse.stop()
		pulse.set(true, send)
		time.Sleep(time.Second)
		synctest.Wait()

		if calls != 1 {
			t.Fatalf("画面切り替え後の生存通知 %d 回", calls)
		}
	})
}

func TestPulseStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var pulse heartbeat
		calls := 0
		pulse.set(true, func() { calls++ })
		time.Sleep(time.Second)
		synctest.Wait()
		pulse.stop()
		before := calls
		time.Sleep(5 * time.Second)
		synctest.Wait()

		if calls != before {
			t.Fatal("切断後の生存通知")
		}
	})
}
