package receiver

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestGrantWithdrawal(t *testing.T) {
	live, stop := context.WithCancel(t.Context())
	defer stop()

	var allowed atomic.Bool
	allowed.Store(true)
	go watchAdministrative(live, watchGrant{allowed: allowed.Load, stop: stop})
	allowed.Store(false)

	select {
	case <-live.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("許可を取り消した共有の管理操作が終了しなかった")
	}
}
