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
	if !windows.GetCurrentProcessToken().IsElevated() {
		return os.ErrPermission
	}

	if err := checkHelperImage(); err != nil {
		return err
	}

	if len(args) == 1 && args[0] == brokerFlag {
		return serveBroker(ctx)
	}

	if !winconsole.OnDefaultDesktop() {
		return os.ErrPermission
	}

	offer, err := winconsole.ParseConsoleLaunch(args)
	if err != nil {
		return err
	}

	process, err := approvedHost(offer)
	if err != nil {
		return err
	}

	defer func() { _ = windows.CloseHandle(process) }()

	return serveHost(ctx, offer, process)
}

func checkHelperImage() error {
	helper, err := winconsole.OpenConsoleHelper()
	if err != nil {
		return err
	}

	defer func() { _ = helper.Close() }()

	if !helper.MatchesProcess(windows.CurrentProcess()) {
		return os.ErrPermission
	}

	return nil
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

	return acceptHost(ctx, hostRequest{path: offer.Path, peer: peer, approved: func() bool {
		event, err := windows.WaitForSingleObject(process, 0)

		return err == nil && event == uint32(windows.WAIT_TIMEOUT)
	}})
}

type hostRequest struct {
	path     string
	peer     *winconsole.ConsolePeer
	approved func() bool
}

func acceptHost(ctx context.Context, request hostRequest) error {
	path, peer, approved := request.path, request.peer, request.approved

	listener, err := winconsole.ListenConsoleAt(path, peer)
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
		return (input.AdministrativeWindow{Approved: approved}).Serve(ctx, pipe)
	}

	companion := consoleCompanion{listener: consent, peer: peer, logon: logon}

	return serveConsentHost(ctx, companionHost{pipe: pipe, approved: approved, companion: companion})
}

func listenHostCompanion(path string, peer *winconsole.ConsolePeer) (*winconsole.ConsentCompanionListener, winconsole.PhysicalLogon) {
	logon, known := winconsole.CurrentPhysicalLogon()
	if !known || winconsole.CheckLoginService() != nil {
		return nil, logon
	}

	listener, _ := winconsole.ListenConsentCompanion(winconsole.ConsentEndpoint{Path: path, Peer: peer, Logon: logon})

	return listener, logon
}

type companionHost struct {
	pipe      *winconsole.ConsolePipe
	approved  func() bool
	companion consoleCompanion
}

func serveConsentHost(ctx context.Context, host companionHost) error {
	pipe, approved := host.pipe, host.approved
	share := make(chan string, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		host.companion.serve(ctx, share)
	}()
	err := (input.AdministrativeWindow{Approved: approved, Started: func(id string) { share <- id }}).Serve(ctx, pipe)
	close(share)
	<-done

	return err
}
