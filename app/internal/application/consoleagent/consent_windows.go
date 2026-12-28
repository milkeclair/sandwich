//go:build windows && amd64

package consoleagent

import (
	"context"
	"io"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

type consoleCompanion struct {
	listener *winconsole.ConsentCompanionListener
	peer     *winconsole.ConsolePeer
	logon    winconsole.PhysicalLogon
}

func (companion consoleCompanion) serve(ctx context.Context, share <-chan string) {
	listener := companion.listener

	client, err := listener.Accept(ctx)
	if err != nil {
		return
	}

	defer func() { _ = client.Close() }()

	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()

	select {
	case <-ctx.Done():
		return
	case approved, open := <-share:
		if open {
			round := activeRound{peer: companion.peer, logon: companion.logon, share: approved}
			round.serve(ctx, client)
		}
	}
}

type activeRound struct {
	peer  *winconsole.ConsolePeer
	logon winconsole.PhysicalLogon
	share string
}

func (round activeRound) serve(ctx context.Context, anchor *winconsole.ConsolePipe) {
	for ctx.Err() == nil {
		mode, path, err := readConsoleRound(anchor, round.share)
		if err != nil {
			return
		}

		switch mode {
		case consentMode:
			round.serveConsent(ctx, path)
		case administrativeMode:
			round.serveInput(ctx, path)
		}
	}
}

func (round activeRound) serveConsent(ctx context.Context, path string) {
	peer, logon, share := round.peer, round.logon, round.share

	listener, err := winconsole.ListenConsentCompanion(winconsole.ConsentEndpoint{Path: path, Peer: peer, Logon: logon})
	if err != nil {
		return
	}

	defer func() { _ = listener.Close() }()

	client, err := listener.Accept(ctx)
	if err != nil {
		return
	}

	defer func() { _ = client.Close() }()

	service, err := signinagent.OpenConsentReceiver(ctx, logon, share)
	if err == nil {
		copyConsent(ctx, client, service)
	}
}

func (round activeRound) serveInput(ctx context.Context, path string) {
	peer, logon, share := round.peer, round.logon, round.share

	approved := func() bool {
		current, known := winconsole.CurrentPhysicalLogon()

		return logon.Matches(current, known) && winconsole.OnDefaultDesktop()
	}
	if !approved() {
		return
	}

	listener, err := winconsole.ListenConsoleAt(path, peer)
	if err != nil {
		return
	}

	defer func() { _ = listener.Close() }()

	client, err := listener.Accept(ctx)
	if err == nil {
		_ = (input.AdministrativeWindow{Approved: approved, Share: share}).Serve(ctx, client)
	}
}

func copyConsent(ctx context.Context, client, service *winconsole.ConsolePipe) {
	defer func() { _ = service.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = service.Close() })
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { _ = service.Close() }()
		_, _ = io.Copy(consentWriter{service}, client)
	}()
	_, _ = io.Copy(consentWriter{client}, service)
	_ = client.Close()
	<-done
}

type consentWriter struct{ *winconsole.ConsolePipe }

func (writer consentWriter) Write(chunk []byte) (int, error) {
	if err := writer.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return 0, err
	}

	return writer.ConsolePipe.Write(chunk)
}
