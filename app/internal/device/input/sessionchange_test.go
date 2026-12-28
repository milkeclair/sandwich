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

		var reply permission
		if json.Unmarshal([]byte(result), &reply) != nil || reply.ID != sample || reply.Enabled || !reply.DesktopLost || gate.TimedOut() {
			t.Fatal("画面の切替を通信断と区別して停止できなかった", result)
		}
	})
}

func TestDesktopLoss(t *testing.T) {
	for _, test := range []lossCase{
		{name: "desktop changed", kind: "alive", desktopLost: true},
		{name: "explicit stop", kind: "stop"},
		{name: "expired lease", kind: "alive", expired: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkDesktopLoss(t, test)
		})
	}
}

type lossCase struct {
	name, kind           string
	expired, desktopLost bool
}

func checkDesktopLoss(t *testing.T, test lossCase) {
	t.Helper()

	driver := &switched{}
	gate := active(driver)
	defer gate.Stop()
	gate.Receive(press, ignore)

	if test.expired {
		gate.deadline = time.Now().Add(-time.Second)
	}

	raw, err := json.Marshal(Event{Kind: test.kind, ID: sample, Seq: 2})
	if err != nil {
		t.Fatal(err)
	}

	var received string
	gate.Receive(string(raw), func(raw string) {
		received = raw

		if gate.active != "" || gate.queue != nil || driver.releases != 1 {
			t.Fatal("入力停止と押下解除の前に通知した")
		}
	})
	assertDesktopLoss(t, desktopStatus{raw: received, lost: test.desktopLost})

	if len(driver.events) != 1 {
		t.Fatal("通常入力を継続した")
	}

	if gate.CheckDesktop(sample) != test.desktopLost || gate.CheckDesktop("other") {
		t.Fatal("停止の理由を別の共有へ渡したか、入力停止の理由を失った")
	}
}

type desktopStatus struct {
	raw  string
	lost bool
}

func assertDesktopLoss(t *testing.T, status desktopStatus) {
	t.Helper()

	raw, lost := status.raw, status.lost

	var reply permission
	if json.Unmarshal([]byte(raw), &reply) != nil || reply.ID != sample || reply.Enabled || reply.DesktopLost != lost {
		t.Fatalf("停止通知が異なる: %s", raw)
	}
}
