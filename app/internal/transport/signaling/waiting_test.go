package signaling

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestSilentWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go watch(ctx, heartbeat{ping: func(wait context.Context) error {
			<-wait.Done()

			return wait.Err()
		}, arrived: make(chan struct{}), cancel: cancel})
		time.Sleep(checkInterval + pongTimeout)
		synctest.Wait()

		if ctx.Err() == nil {
			t.Fatal("無応答の受付を止められない")
		}
	})
}

func TestHealthyWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		checks := 0
		go watch(ctx, heartbeat{ping: func(context.Context) error {
			checks++

			return nil
		}, arrived: make(chan struct{}), cancel: cancel})
		time.Sleep(3 * checkInterval)
		synctest.Wait()

		if checks != 3 || ctx.Err() != nil {
			t.Fatal("応答中の受付を維持できない")
		}
	})
}

func TestRequestDuringPing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		arrived := make(chan struct{})
		go watch(ctx, heartbeat{ping: func(wait context.Context) error {
			close(arrived)
			<-wait.Done()

			return wait.Err()
		}, arrived: arrived, cancel: cancel})
		time.Sleep(checkInterval + pongTimeout)
		synctest.Wait()

		if ctx.Err() != nil {
			t.Fatal("着信後も応答確認で接続が切れた")
		}
	})
}

func TestStopWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go watch(ctx, heartbeat{ping: func(context.Context) error {
			t.Error("停止した受付の応答を確認した")

			return nil
		}, arrived: make(chan struct{}), cancel: cancel})
		synctest.Wait()
		cancel()
		time.Sleep(2 * checkInterval)
	})
}
