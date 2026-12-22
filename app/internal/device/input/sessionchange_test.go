package input

import (
	"encoding/json"
	"testing"
	"testing/synctest"
	"time"
)

type switched struct{ recorder }

func (r *switched) safe() bool { return len(r.events) == 0 }

func TestSwitchQueued(t *testing.T) {
	r := &switched{}
	g := active(r)
	defer g.Stop()
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyB","down":true}`, ignore)
	g.Receive(press, ignore)
	if len(r.events) != 1 {
		t.Fatalf("画面切替後の待機入力も処理した %+v", r.events)
	}
}

func TestSwitchRelease(t *testing.T) {
	r := &switched{}
	g := active(r)
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyB","down":true}`, ignore)
	g.Receive(press, ignore)
	if r.releases != 1 || g.queue != nil || g.active != "" {
		t.Fatal("操作できなくなった接続の押下状態または未処理入力が残った")
	}
}

func TestSwitchIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &switched{}
		g := Gate{driver: r}
		defer g.Stop()
		var result string
		g.Receive(allow, func(raw string) { result = raw })
		g.Receive(press, ignore)
		time.Sleep(watchInterval)
		synctest.Wait()
		var reply struct {
			ID      string
			Enabled bool
		}
		if json.Unmarshal([]byte(result), &reply) != nil || reply.ID != sample || reply.Enabled || g.TimedOut() {
			t.Fatal("画面の切替を通信断と区別して停止できなかった", result)
		}
	})
}
