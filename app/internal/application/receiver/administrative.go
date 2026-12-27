package receiver

import (
	"context"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const administrativePreparationWindow = 25 * time.Second

type administrativeOffer struct {
	device  pairing.Device
	channel input.AdministrativeChannel
	expires time.Time
	timer   *time.Timer
}

type administrativeSlot struct {
	mu      sync.Mutex
	pending *administrativeOffer
	closed  bool
}

// PrepareAdministrative は現地で指定した登録端末の次の共有にだけ補助チャネルを準備する。
// 失敗時のチャネルの所有者は呼び出し側。
func (h *Host) PrepareAdministrative(ctx context.Context, device pairing.Device, channel input.AdministrativeChannel) bool {
	if ctx.Err() != nil || h.admin == nil || channel == nil || !h.Stopped() || h.Busy() ||
		!h.Devices.KnownAdministrativePeer(ctx, device) {
		return false
	}

	return ctx.Err() == nil && h.admin.prepare(device, channel, administrativePreparationWindow)
}

type administrativeViewer interface {
	AdministrativeViewer(context.Context, string) (pairing.Device, bool)
}

func (slot *administrativeSlot) attach(viewer administrativeViewer) func(context.Context, string, *input.Gate) {
	return func(ctx context.Context, local string, gate *input.Gate) {
		if !slot.waiting() || ctx.Err() != nil {
			return
		}

		device, ok := viewer.AdministrativeViewer(ctx, local)
		if !ok || ctx.Err() != nil {
			return
		}

		channel := slot.take(device)
		if channel != nil && !gate.ArmAdministrative(local, channel, func() bool { return ctx.Err() == nil }) {
			_ = channel.Close()
		}
	}
}

func (slot *administrativeSlot) waiting() bool {
	slot.mu.Lock()
	defer slot.mu.Unlock()

	return slot.pending != nil && time.Now().Before(slot.pending.expires)
}

func (slot *administrativeSlot) prepare(device pairing.Device, channel input.AdministrativeChannel, duration time.Duration) bool {
	slot.mu.Lock()
	if slot.closed {
		slot.mu.Unlock()
		return false
	}

	previous := slot.pending
	offer := &administrativeOffer{device: device, channel: channel, expires: time.Now().Add(duration)}
	offer.timer = time.AfterFunc(duration, func() { slot.expire(offer) })
	slot.pending = offer
	slot.mu.Unlock()
	closeAdministrative(previous)

	return true
}

func (slot *administrativeSlot) take(device pairing.Device) input.AdministrativeChannel {
	slot.mu.Lock()
	defer slot.mu.Unlock()

	offer := slot.pending
	if offer == nil || device != offer.device || !time.Now().Before(offer.expires) {
		return nil
	}

	slot.pending = nil
	offer.timer.Stop()
	return offer.channel
}

func (slot *administrativeSlot) expire(offer *administrativeOffer) {
	slot.mu.Lock()
	if slot.pending != offer {
		slot.mu.Unlock()
		return
	}

	slot.pending = nil
	slot.mu.Unlock()
	closeAdministrative(offer)
}

func (slot *administrativeSlot) close() {
	slot.mu.Lock()
	slot.closed = true
	offer := slot.pending
	slot.pending = nil
	slot.mu.Unlock()
	closeAdministrative(offer)
}

func (slot *administrativeSlot) cancelPending() {
	slot.mu.Lock()
	offer := slot.pending
	slot.pending = nil
	slot.mu.Unlock()
	closeAdministrative(offer)
}

func closeAdministrative(offer *administrativeOffer) {
	if offer != nil {
		offer.timer.Stop()
		_ = offer.channel.Close()
	}
}
