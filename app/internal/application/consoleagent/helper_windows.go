//go:build windows && amd64

package consoleagent

import (
	"context"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

// Serve は正式に導入された補助実行ファイルの入口。Windows の承認を経た通常デスクトップだけを扱う。
func Serve(ctx context.Context, args []string) error {
	if !windows.GetCurrentProcessToken().IsElevated() || !winconsole.OnDefaultDesktop() {
		return os.ErrPermission
	}

	offer, err := winconsole.ParseConsoleLaunch(args)
	if err != nil {
		return err
	}

	helper, err := winconsole.OpenConsoleHelper()
	if err != nil {
		return err
	}

	defer func() { _ = helper.Close() }()

	if !helper.MatchesProcess(windows.CurrentProcess()) {
		return os.ErrPermission
	}

	process, err := approvedHost(offer)
	if err != nil {
		return err
	}

	defer func() { _ = windows.CloseHandle(process) }()

	return serveHost(ctx, offer, process)
}

func approvedHost(offer winconsole.PipeLaunch) (windows.Handle, error) {
	host, err := winconsole.OpenConsoleHost()
	if err != nil {
		return 0, err
	}

	defer func() { _ = host.Close() }()

	process, err := winconsole.OpenLauncher(offer)
	if err != nil {
		return 0, err
	}

	if !host.MatchesProcess(process) {
		_ = windows.CloseHandle(process)

		return 0, os.ErrPermission
	}

	return process, nil
}

func serveHost(ctx context.Context, offer winconsole.PipeLaunch, process windows.Handle) error {
	peer, err := winconsole.PinConsolePeer(process)
	if err != nil {
		return err
	}

	defer func() { _ = peer.Close() }()

	return acceptHost(ctx, offer.Path, peer, func() bool {
		event, err := windows.WaitForSingleObject(process, 0)

		return err == nil && event == uint32(windows.WAIT_TIMEOUT)
	})
}

func acceptHost(ctx context.Context, path string, peer *winconsole.ConsolePeer, approved func() bool) error {
	listener, err := winconsole.ListenConsolePipeAt(path, peer)
	if err != nil {
		return err
	}

	defer func() { _ = listener.Close() }()

	consent, logon := listenHostCompanion(path, peer)
	if consent != nil {
		defer func() { _ = consent.Close() }()
	}

	pipe, err := listener.Accept(ctx)
	if err != nil {
		return err
	}

	if consent == nil {
		return input.ServeAdministrativeWindow(ctx, pipe, approved, "", nil)
	}

	return serveHostWithConsent(ctx, pipe, approved, func(share <-chan string) {
		serveConsentCompanion(ctx, consent, peer, logon, share)
	})
}

func listenHostCompanion(path string, peer *winconsole.ConsolePeer) (*winconsole.ConsentCompanionListener, winconsole.PhysicalLogon) {
	logon, known := winconsole.CurrentPhysicalLogon()
	if !known || winconsole.CheckPhysicalSignInService() != nil {
		return nil, logon
	}

	listener, _ := winconsole.ListenConsentCompanion(path, peer, logon)

	return listener, logon
}

func serveHostWithConsent(ctx context.Context, pipe *winconsole.ConsolePipe, approved func() bool, companion func(<-chan string)) error {
	share := make(chan string, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		companion(share)
	}()
	err := input.ServeAdministrativeWindow(ctx, pipe, approved, "", func(id string) { share <- id })
	close(share)
	<-done

	return err
}
