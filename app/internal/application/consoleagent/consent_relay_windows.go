//go:build windows && amd64

package consoleagent

import (
	"context"
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

type consentRelay struct {
	*winconsole.ConsolePipe
	peer  *winconsole.ConsolePeer
	logon winconsole.PhysicalLogon
	relayRound
	relayClosure
}

type relayRound struct {
	mu    sync.Mutex
	round *winconsole.ConsolePipe
}

type relayClosure struct {
	close    sync.Once
	closeErr error
}

func connectConsentRelay(path string, process windows.Handle) *consentRelay {
	logon, ok := winconsole.CurrentPhysicalLogon()
	if !ok || winconsole.CheckLoginService() != nil {
		return nil
	}

	peer, err := winconsole.PinConsolePeer(process)
	if err != nil {
		return nil
	}

	pipe, err := winconsole.DialConsentCompanion(winconsole.ConsentEndpoint{Path: path, Peer: peer, Logon: logon})
	if err != nil {
		_ = peer.Close()

		return nil
	}

	return &consentRelay{ConsolePipe: pipe, peer: peer, logon: logon}
}

func (relay *consentRelay) Open(ctx context.Context, share string) (io.ReadWriteCloser, error) {
	return relay.open(ctx, consentMode, share)
}

func (relay *consentRelay) OpenAdministrative(ctx context.Context, share string) (input.AdministrativeChannel, error) {
	same, normal := relay.DesktopReturn()
	if !same || !normal {
		return nil, os.ErrPermission
	}

	return relay.open(ctx, administrativeMode, share)
}

func (relay *consentRelay) open(ctx context.Context, mode consoleMode, share string) (*winconsole.ConsolePipe, error) {
	relay.mu.Lock()
	defer relay.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if relay.round != nil {
		_ = relay.round.Close()
		relay.round = nil
	}

	nonce := uuid.New()

	if err := relay.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return nil, err
	}

	if err := writeConsoleRound(relay, consoleRound{mode: mode, share: share, nonce: nonce}); err != nil {
		return nil, err
	}

	const timeout = 2 * time.Second
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	pipe, err := relay.dialRound(wait, mode, winconsole.ConsoleRoundPath(nonce))
	if err != nil {
		return nil, err
	}

	relay.round = pipe

	return pipe, nil
}

func (relay *consentRelay) dialRound(ctx context.Context, mode consoleMode, path string) (*winconsole.ConsolePipe, error) {
	const interval = 25 * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		var pipe *winconsole.ConsolePipe

		var err error
		if mode == consentMode {
			pipe, err = winconsole.DialConsentCompanion(winconsole.ConsentEndpoint{Path: path, Peer: relay.peer, Logon: relay.logon})
		} else {
			pipe, err = winconsole.DialConsolePipe(path, relay.peer)
		}

		if err == nil {
			if err := ctx.Err(); err != nil {
				_ = pipe.Close()

				return nil, err
			}

			return pipe, nil
		}

		if !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) && !errors.Is(err, windows.ERROR_PIPE_BUSY) {
			return nil, err
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}

	return nil, ctx.Err()
}

func (relay *consentRelay) DesktopReturn() (same, normal bool) {
	current, known := winconsole.CurrentPhysicalLogon()
	if !relay.logon.Matches(current, known) {
		return false, false
	}

	if !winconsole.OnDefaultDesktop() {
		return true, false
	}

	if winconsole.CheckLoginService() != nil {
		return false, false
	}

	current, known = winconsole.CurrentPhysicalLogon()

	return relay.logon.Matches(current, known), winconsole.OnDefaultDesktop()
}

func (relay *consentRelay) Close() error {
	relay.close.Do(func() {
		relay.closeErr = errors.Join(relay.ConsolePipe.Close(), relay.peer.Close())
		relay.mu.Lock()
		defer relay.mu.Unlock()

		if relay.round != nil {
			_ = relay.round.Close()
			relay.round = nil
		}
	})

	return relay.closeErr
}
