package receiver

import (
	"context"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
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

	return ctx.Err() == nil && h.admin.prepare(preparation{device: device, channel: channel, duration: administrativePreparationWindow})
}

type administrativeViewer interface {
	AdministrativeViewer(context.Context, string) (pairing.Device, bool)
}

type consentRelaySource interface {
	TakeConsentRelay() consoleagent.ConsentRelay
}

func (slot *administrativeSlot) attach(viewer administrativeViewer) func(context.Context, string, *input.Gate) *consoleagent.ShareConsent {
	return func(ctx context.Context, local string, gate *input.Gate) *consoleagent.ShareConsent {
		if !slot.waiting() || ctx.Err() != nil {
			return nil
		}

		device, matched := viewer.AdministrativeViewer(ctx, local)
		if !matched || ctx.Err() != nil {
			return nil
		}

		channel := slot.take(device)
		if channel == nil {
			return nil
		}

		if !gate.ArmAdministrative(local, input.AdministrativeGrant{Channel: channel, Approved: func() bool { return ctx.Err() == nil }}) {
			_ = channel.Close()

			return nil
		}

		source, ok := channel.(consentRelaySource)
		if !ok {
			return nil
		}

		return consoleagent.BindShareConsent(ctx, local, source.TakeConsentRelay())
	}
}

func (slot *administrativeSlot) waiting() bool {
	slot.mu.Lock()
	defer slot.mu.Unlock()

	return slot.pending != nil && time.Now().Before(slot.pending.expires)
}

type preparation struct {
	device   pairing.Device
	channel  input.AdministrativeChannel
	duration time.Duration
}

func (slot *administrativeSlot) prepare(prep preparation) bool {
	device, channel, duration := prep.device, prep.channel, prep.duration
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
