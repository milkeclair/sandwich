package input

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"
	"time"
)

type recordingAdministrativeChannel struct {
	bytes.Buffer
	deadline time.Time
	closed   bool
	fail     bool
}

func (channel *recordingAdministrativeChannel) Write(data []byte) (int, error) {
	if channel.fail {
		return 0, io.ErrClosedPipe
	}

	return channel.Buffer.Write(data)
}

func (channel *recordingAdministrativeChannel) Close() error {
	channel.closed = true

	return nil
}

func (channel *recordingAdministrativeChannel) SetDeadline(deadline time.Time) error {
	channel.deadline = deadline

	return nil
}

func TestAdministrativeInputUsesOnlyTheAuthorizedChannel(t *testing.T) {
	normal := &administrativeTargetRecorder{elevated: true}
	gate := active(normal)
	relay := &recordingAdministrativeChannel{}
	if gate.ArmAdministrative("other", relay, func() bool { return true }) {
		t.Fatal("別の接続のチャネルを採用した")
	}
	if !gate.ArmAdministrative(sample, relay, func() bool { return true }) {
		t.Fatal("許可済みチャネルを採用できなかった")
	}

	gate.Receive(press, ignore)
	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyA","down":false}`, ignore)

	var event managerAction
	decoder := json.NewDecoder(relay)
	if decoder.Decode(&event) != nil || event.Kind != "begin" || event.Share != sample {
		t.Fatal("共有開始通知が入力より先に送られなかった")
	}
	event = managerAction{}
	if decoder.Decode(&event) != nil || event.Kind != "key" || event.Code != "KeyA" {
		t.Fatal("管理操作のチャネルにキーが届かなかった")
	}
	if relay.deadline.IsZero() || decoder.More() || len(normal.events) != 0 {
		t.Fatal("期限のない送出、解放の重複、または通常経路への重複送信")
	}

	gate.Stop()
	if !relay.closed {
		t.Fatal("共有終了後もチャネルが開いている")
	}
}

func TestFailedAdministrativeInputDoesNotReplayQueuedEvents(t *testing.T) {
	normal := &administrativeTargetRecorder{elevated: true}
	gate := active(normal)
	relay := &recordingAdministrativeChannel{}
	if !gate.ArmAdministrative(sample, relay, func() bool { return true }) {
		t.Fatal("許可済みチャネルを採用できなかった")
	}
	relay.fail = true

	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyB","down":true}`, ignore)
	gate.Receive(press, ignore)
	if !relay.closed || gate.active == "" || len(normal.events) != 0 {
		t.Fatal("通信失敗後に古い操作を別経路に再送した、または通常共有を止めた")
	}

	gate.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":3,"monitor":1,"code":"KeyC","down":true}`, ignore)
	if len(normal.events) != 1 || normal.events[0].Code != "KeyC" {
		t.Fatal("新しい入力で通常経路に戻れなかった")
	}
}

func TestAdministrativeInputStopsWhenApprovalIsRevoked(t *testing.T) {
	normal := &administrativeTargetRecorder{elevated: true}
	gate := active(normal)
	relay := &recordingAdministrativeChannel{}
	approved := true
	if !gate.ArmAdministrative(sample, relay, func() bool { return approved }) {
		t.Fatal("許可済みチャネルを採用できなかった")
	}
	relay.Reset()

	approved = false
	gate.Receive(press, ignore)
	if !relay.closed || relay.Len() != 0 || len(normal.events) != 0 {
		t.Fatal("許可撤回後に入力が届いた")
	}
}

func TestAdministrativeWheelUsesTheCurrentCursor(t *testing.T) {
	action, ok := administrativeAction(Event{Kind: "wheel", action: action{Y: -44, Code: "pixel"}}, &managerTarget{Window: 42, PID: 9})
	if !ok || action.Point != nil || action.Scroll != -44 {
		t.Fatalf("スクロール量をポインター座標として転送した: %+v", action)
	}
}

type administrativeTargetRecorder struct {
	recorder
	elevated bool
}

func (driver *administrativeTargetRecorder) administrativeTarget(Event) *managerTarget {
	if !driver.elevated {
		return nil
	}
	return &managerTarget{Window: 42, PID: 9}
}

func TestAdministrativeRelayPreservesNormalWindowInput(t *testing.T) {
	normal := &administrativeTargetRecorder{}
	gate := active(normal)
	defer gate.Stop()

	channel := &recordingAdministrativeChannel{}
	if !gate.ArmAdministrative(sample, channel, func() bool { return true }) {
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
