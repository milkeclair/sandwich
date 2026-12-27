package receiver

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type administrativeTestChannel struct{ closed chan struct{} }

func (channel *administrativeTestChannel) Close() error {
	close(channel.closed)

	return nil
}

func (*administrativeTestChannel) SetDeadline(time.Time) error { return nil }
func (*administrativeTestChannel) Write(data []byte) (int, error) {
	return len(data), nil
}

func TestAdministrativePreparationMatchesFullRegistrationOnce(t *testing.T) {
	var slot administrativeSlot
	defer slot.close()
	channel := &administrativeTestChannel{closed: make(chan struct{})}
	device := pairing.Device{ID: "test-device", Key: "test-key", Binding: "first"}
	if !slot.prepare(device, channel, time.Minute) {
		t.Fatal("管理操作を準備できない")
	}

	changed := device
	changed.Binding = "next"
	if slot.take(changed) != nil {
		t.Fatal("別の登録の組に管理操作を渡した")
	}
	if slot.take(device) != channel || slot.take(device) != nil {
		t.Fatal("対象の登録にチャネルを一度だけ渡せなかった")
	}
}

func TestAdministrativePreparationExpires(t *testing.T) {
	var slot administrativeSlot
	defer slot.close()
	channel := &administrativeTestChannel{closed: make(chan struct{})}
	device := pairing.Device{ID: "test-device"}
	if !slot.prepare(device, channel, time.Millisecond) {
		t.Fatal("管理操作を準備できない")
	}

	select {
	case <-channel.closed:
	case <-time.After(time.Second):
		t.Fatal("期限後も管理操作のチャネルが開いている")
	}
	if slot.take(device) != nil {
		t.Fatal("期限切れの管理操作を使えた")
	}
}

func TestAdministrativePreparationClosesWithHost(t *testing.T) {
	var slot administrativeSlot
	channel := &administrativeTestChannel{closed: make(chan struct{})}
	if !slot.prepare(pairing.Device{ID: "test-device"}, channel, time.Minute) {
		t.Fatal("管理操作を準備できない")
	}

	slot.close()
	select {
	case <-channel.closed:
	default:
		t.Fatal("ホスト停止後も管理操作のチャネルが開いている")
	}
	if slot.waiting() || slot.prepare(pairing.Device{}, channel, time.Minute) {
		t.Fatal("停止済みホストが管理操作を再準備できた")
	}
}

func TestStopReceivingCancelsAdministrativePreparation(t *testing.T) {
	var host Host
	host.Configure(Config{File: filepath.Join(t.TempDir(), "endpoint"), Origin: origin})
	defer host.Close()

	channel := &administrativeTestChannel{closed: make(chan struct{})}
	device := pairing.Device{ID: "test-device"}
	if !host.admin.prepare(device, channel, time.Minute) {
		t.Fatal("管理操作を準備できない")
	}
	if err := host.SetPaused(true); err != nil {
		t.Fatal(err)
	}
	select {
	case <-channel.closed:
	default:
		t.Fatal("受信停止で準備中のチャネルが残った")
	}
	if host.admin.take(device) != nil {
		t.Fatal("受信停止前の許可を使用できた")
	}
}
