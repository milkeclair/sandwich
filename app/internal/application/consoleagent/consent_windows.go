//go:build windows && amd64

package consoleagent

import (
	"context"
	"errors"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func serveConsentCompanion(ctx context.Context, listener *winconsole.ConsentCompanionListener, logon winconsole.PhysicalLogon, share <-chan string) {
	client, err := listener.Accept(ctx)
	if err != nil {
		return
	}
	defer client.Close()

	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()
	select {
	case <-ctx.Done():
		return
	case approved, open := <-share:
		if !open || verifyConsentShare(client, approved) != nil {
			return
		}
		service, err := signinagent.OpenConsentReceiver(ctx, logon, approved)
		if err != nil {
			return
		}
		copyConsent(ctx, client, service)
	}
}

func copyConsent(ctx context.Context, client, service *winconsole.ConsolePipe) {
	defer service.Close()
	stop := context.AfterFunc(ctx, func() { _ = service.Close() })
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer service.Close()
		_, _ = io.Copy(consentWriter{service}, client)
	}()
	_, _ = io.Copy(consentWriter{client}, service)
	_ = client.Close()
	<-done
}

type consentWriter struct{ *winconsole.ConsolePipe }

func (writer consentWriter) Write(data []byte) (int, error) {
	if err := writer.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return 0, err
	}
	return writer.ConsolePipe.Write(data)
}

type consentRelay struct {
	*winconsole.ConsolePipe
	peer     *winconsole.ConsolePeer
	logon    winconsole.PhysicalLogon
	opened   atomic.Bool
	close    sync.Once
	closeErr error
}

func connectConsentRelay(path string, process windows.Handle) *consentRelay {
	logon, ok := winconsole.CurrentPhysicalLogon()
	if !ok || winconsole.CheckPhysicalSignInService() != nil {
		return nil
	}
	peer, err := winconsole.PinConsolePeer(process)
	if err != nil {
		return nil
	}
	pipe, err := winconsole.DialConsentCompanion(path, peer, logon)
	if err != nil {
		_ = peer.Close()
		return nil
	}
	return &consentRelay{ConsolePipe: pipe, peer: peer, logon: logon}
}

func (relay *consentRelay) Open(ctx context.Context, share string) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !relay.opened.CompareAndSwap(false, true) {
		return nil, os.ErrPermission
	}
	stop := context.AfterFunc(ctx, func() { _ = relay.Close() })
	defer stop()
	if err := relay.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		_ = relay.Close()
		return nil, err
	}
	if err := signinagent.WriteConsentRequest(relay, share); err != nil {
		_ = relay.Close()
		return nil, err
	}
	if err := relay.SetWriteDeadline(time.Time{}); err != nil {
		_ = relay.Close()
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		_ = relay.Close()
		return nil, err
	}
	return relay, nil
}

func (relay *consentRelay) DesktopReturn() (same, normal bool) {
	current, known := winconsole.CurrentPhysicalLogon()
	if !relay.logon.Matches(current, known) {
		return false, false
	}

	if !winconsole.OnDefaultDesktop() {
		return true, false
	}

	if winconsole.CheckPhysicalSignInService() != nil {
		return false, false
	}

	current, known = winconsole.CurrentPhysicalLogon()
	return relay.logon.Matches(current, known), winconsole.OnDefaultDesktop()
}

func (relay *consentRelay) Close() error {
	relay.close.Do(func() { relay.closeErr = errors.Join(relay.ConsolePipe.Close(), relay.peer.Close()) })
	return relay.closeErr
}
