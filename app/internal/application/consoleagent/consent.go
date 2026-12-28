package consoleagent

import (
	"context"
	"io"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

// ConsentRelay is independent of the normal-desktop input pipe but belongs to the same approved share.
type ConsentRelay interface {
	Open(context.Context, string) (io.ReadWriteCloser, error)
	Close() error
}

// ShareConsent keeps a UAC relay bound to one authenticated share until it ends.
type ShareConsent struct {
	relay  ConsentRelay
	share  string
	ctx    context.Context
	cancel context.CancelFunc
	closed sync.Once
}

func BindShareConsent(ctx context.Context, share string, relay ConsentRelay) *ShareConsent {
	if relay == nil {
		return nil
	}

	if ctx.Err() != nil {
		_ = relay.Close()

		return nil
	}

	live, cancel := context.WithCancel(ctx)
	consent := &ShareConsent{relay: relay, share: share, ctx: live, cancel: cancel}
	context.AfterFunc(live, consent.closeRelay)

	return consent
}

func (consent *ShareConsent) Open() (io.ReadWriteCloser, error) {
	if err := consent.ctx.Err(); err != nil {
		return nil, err
	}

	return consent.relay.Open(consent.ctx, consent.share)
}

// DesktopReturn checks the physical logon pinned when the relay was prepared.
func (consent *ShareConsent) DesktopReturn() (same, normal bool) {
	scope, ok := consent.relay.(interface {
		DesktopReturn() (bool, bool)
	})
	if !ok {
		return false, false
	}

	return scope.DesktopReturn()
}

func (consent *ShareConsent) Close() {
	consent.cancel()
	consent.closeRelay()
}

func (consent *ShareConsent) closeRelay() {
	consent.closed.Do(func() { _ = consent.relay.Close() })
}

// OpenAdministrative reopens the signed helper for the same approved share on Default.
func (consent *ShareConsent) OpenAdministrative() (input.AdministrativeChannel, error) {
	if err := consent.ctx.Err(); err != nil {
		return nil, err
	}

	scope, ok := consent.relay.(interface {
		OpenAdministrative(context.Context, string) (input.AdministrativeChannel, error)
	})
	if !ok {
		return nil, nil
	}

	return scope.OpenAdministrative(consent.ctx, consent.share)
}
