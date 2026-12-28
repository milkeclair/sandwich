package receiver

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type administrativeTestChannel struct{ closed chan struct{} }

func (channel *administrativeTestChannel) Close() error {
	close(channel.closed)

	return nil
}

func (*administrativeTestChannel) SetDeadline(time.Time) error { return nil }

func (*administrativeTestChannel) Write(payload []byte) (int, error) {
	return len(payload), nil
}

type consentTestChannel struct {
	administrativeTestChannel
	taken bool
}

func (channel *consentTestChannel) TakeConsentRelay() consoleagent.ConsentRelay {
	channel.taken = true

	return nil
}

type administrativeTestViewer struct{ device pairing.Device }

func (viewer administrativeTestViewer) AdministrativeViewer(context.Context, string) (pairing.Device, bool) {
	return viewer.device, true
}

func TestConsentArming(t *testing.T) {
	var slot administrativeSlot
	defer slot.close()

	channel := &consentTestChannel{
		closed: make(chan struct{}),
	}
	device := pairing.Device{ID: "test-device", Key: "test-key", Binding: "first"}

	if !slot.prepare(preparation{device: device, channel: channel, duration: time.Minute}) {
		t.Fatal("管理操作を準備できない")
	}

	other := device
	other.Binding = "other"
	const share = "12345678-1234-1234-1234-123456789012"

	gate := new(input.Gate)
	if got := slot.attach(administrativeTestViewer{device: other})(t.Context(), share, gate); got != nil || channel.taken || !slot.waiting() {
		t.Fatal("別の登録端末が管理操作の準備を消費した")
	}

	if got := slot.attach(administrativeTestViewer{device: device})(t.Context(), share, gate); got != nil || channel.taken {
		t.Fatal("入力ゲートの拒否後にUAC中継を渡した")
	}

	select {
	case <-channel.closed:
	default:
		t.Fatal("入力ゲートの拒否後も管理チャネルが残った")
	}
}

func TestPreparationBinding(t *testing.T) {
	var slot administrativeSlot
	defer slot.close()
	channel := &administrativeTestChannel{closed: make(chan struct{})}

	device := pairing.Device{ID: "test-device", Key: "test-key", Binding: "first"}
	if !slot.prepare(preparation{device: device, channel: channel, duration: time.Minute}) {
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
	if !slot.prepare(preparation{device: device, channel: channel, duration: time.Millisecond}) {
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

func TestPreparationCleanup(t *testing.T) {
	var slot administrativeSlot

	channel := &administrativeTestChannel{closed: make(chan struct{})}
	if !slot.prepare(preparation{device: pairing.Device{ID: "test-device"}, channel: channel, duration: time.Minute}) {
		t.Fatal("管理操作を準備できない")
	}

	slot.close()

	select {
	case <-channel.closed:
	default:
		t.Fatal("ホスト停止後も管理操作のチャネルが開いている")
	}

	if slot.waiting() || slot.prepare(preparation{device: pairing.Device{}, channel: channel, duration: time.Minute}) {
		t.Fatal("停止済みホストが管理操作を再準備できた")
	}
}

func TestReceiverCancellation(t *testing.T) {
	var host Host
	host.Configure(Config{File: filepath.Join(t.TempDir(), "endpoint"), Origin: "https://sandwich.example/"})
	defer host.Close()

	channel := &administrativeTestChannel{closed: make(chan struct{})}

	device := pairing.Device{ID: "test-device"}
	if !host.admin.prepare(preparation{device: device, channel: channel, duration: time.Minute}) {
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
