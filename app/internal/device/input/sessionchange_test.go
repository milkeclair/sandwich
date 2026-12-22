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
	driver := &switched{}
	gate := active(driver)
	defer gate.Stop()
	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyB","down":true}`, ignore)
	gate.Receive(press, ignore)

	if len(driver.events) != 1 {
		t.Fatalf("画面切替後の待機入力も処理した %+v", driver.events)
	}
}

func TestSwitchRelease(t *testing.T) {
	driver := &switched{}
	gate := active(driver)
	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyB","down":true}`, ignore)
	gate.Receive(press, ignore)

	if driver.releases != 1 || gate.queue != nil || gate.active != "" {
		t.Fatal("操作できなくなった接続の押下状態または未処理入力が残った")
	}
}

func TestSwitchIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		driver := &switched{}
		gate := Gate{driver: driver}
		defer gate.Stop()
		var result string
		gate.Receive(allow, func(raw string) { result = raw })
		gate.Receive(press, ignore)
		time.Sleep(watchInterval)
		synctest.Wait()

		var reply struct {
			ID      string
			Enabled bool
		}
		if json.Unmarshal([]byte(result), &reply) != nil || reply.ID != sample || reply.Enabled || gate.TimedOut() {
			t.Fatal("画面の切替を通信断と区別して停止できなかった", result)
		}
	})
}
