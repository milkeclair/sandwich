package consoleagent

import (
	"context"
	"io"
	"os"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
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

func verifyConsentShare(src io.Reader, share string) error {
	requested, err := signinagent.ReadConsentRequest(src)
	if err != nil {
		return err
	}
	if requested.String() != share {
		return os.ErrPermission
	}
	return nil
}
