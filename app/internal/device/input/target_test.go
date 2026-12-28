package input

import (
	"encoding/json"
	"testing"
)

func TestWheelTarget(t *testing.T) {
	action, ok := administrativeAction(Event{Kind: "wheel", Y: -44, Code: "pixel"}, &managerTarget{Window: 42, PID: 9})
	if !ok || action.Point != nil || action.Scroll != -44 {
		t.Fatalf("スクロール量をポインター座標として転送した: %+v", action)
	}
}

type administrativeTargetRecorder struct {
	recorder
	elevated bool
	window   uint64
}

func (driver *administrativeTargetRecorder) administrativeTarget(Event) *managerTarget {
	if !driver.elevated {
		return nil
	}

	if driver.window != 0 {
		return &managerTarget{Window: driver.window, PID: 9}
	}

	return &managerTarget{Window: 42, PID: 9}
}

func TestQueuedTarget(t *testing.T) {
	normal := &administrativeTargetRecorder{elevated: true, window: 42}
	gate := active(normal)
	defer gate.Stop()

	channel := &recordingAdministrativeChannel{}
	if !gate.ArmAdministrative(sample, AdministrativeGrant{Channel: channel, Approved: func() bool { return true }}) {
		t.Fatal("管理操作を開始できなかった")
	}

	channel.Reset()

	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyB","down":true}`, ignore)
	normal.window = 43
	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"alive","seq":1}`, ignore)
	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":3,"monitor":1,"code":"KeyC","down":true}`, ignore)

	decoder := json.NewDecoder(channel)

	var alive, key managerAction
	if decoder.Decode(&alive) != nil || alive.Kind != "keepalive" || decoder.Decode(&key) != nil ||
		key.Code != "KeyC" || key.Target == nil || key.Target.Window != 43 || decoder.More() || len(normal.events) != 0 {
		t.Fatal("順序待ちの操作が別ウィンドウに届いた、または新しい入力を処理できなかった")
	}
}

func TestOrdinaryInput(t *testing.T) {
	normal := &administrativeTargetRecorder{}
	gate := active(normal)
	defer gate.Stop()

	channel := &recordingAdministrativeChannel{}
	if !gate.ArmAdministrative(sample, AdministrativeGrant{Channel: channel, Approved: func() bool { return true }}) {
		t.Fatal("許可済みチャネルを採用できなかった")
	}

	channel.Reset()
	gate.Receive(press, ignore)

	if len(normal.events) != 1 || channel.Len() != 0 || channel.closed {
		t.Fatal("通常アプリを操作したときに管理操作へ転送した")
	}

	normal.elevated = true
	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyB","down":true}`, ignore)

	if len(normal.events) != 1 || channel.Len() == 0 || normal.releases != 2 {
		t.Fatal("昇格済みアプリへの切替時に通常入力を解放し、管理操作へ転送できなかった")
	}

	var action struct {
		Target struct {
			Window uint64
			PID    uint32
		}
	}
	if json.NewDecoder(channel).Decode(&action) != nil || action.Target.Window != 42 || action.Target.PID != 9 {
		t.Fatal("管理操作の送出時に確認した対象ウィンドウが補助プロセスに伝わらない")
	}
}
