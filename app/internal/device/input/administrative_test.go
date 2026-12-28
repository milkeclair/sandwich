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

func (channel *recordingAdministrativeChannel) Write(payload []byte) (int, error) {
	if channel.fail {
		return 0, io.ErrClosedPipe
	}

	return channel.Buffer.Write(payload)
}

func (channel *recordingAdministrativeChannel) Close() error {
	channel.closed = true

	return nil
}

func (channel *recordingAdministrativeChannel) SetDeadline(deadline time.Time) error {
	channel.deadline = deadline

	return nil
}

func TestAuthorizedInput(t *testing.T) {
	normal, relay := &administrativeTargetRecorder{elevated: true}, &recordingAdministrativeChannel{}
	gate := active(normal)

	if gate.ArmAdministrative("other", AdministrativeGrant{Channel: relay, Approved: func() bool { return true }}) {
		t.Fatal("別の接続のチャネルを採用した")
	}

	if !gate.ArmAdministrative(sample, AdministrativeGrant{Channel: relay, Approved: func() bool { return true }}) {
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

func TestFailedInput(t *testing.T) {
	normal := &administrativeTargetRecorder{elevated: true}
	gate := active(normal)

	relay := &recordingAdministrativeChannel{}
	if !gate.ArmAdministrative(sample, AdministrativeGrant{Channel: relay, Approved: func() bool { return true }}) {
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

func TestRevokedInput(t *testing.T) {
	normal := &administrativeTargetRecorder{elevated: true}
	gate := active(normal)
	relay := &recordingAdministrativeChannel{}
	approved := true

	if !gate.ArmAdministrative(sample, AdministrativeGrant{Channel: relay, Approved: func() bool { return approved }}) {
		t.Fatal("許可済みチャネルを採用できなかった")
	}

	relay.Reset()

	approved = false
	gate.Receive(press, ignore)

	if !relay.closed || relay.Len() != 0 || len(normal.events) != 0 {
		t.Fatal("許可撤回後に入力が届いた")
	}
}
