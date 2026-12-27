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
	defer helper.Close()
	if !helper.MatchesProcess(windows.CurrentProcess()) {
		return os.ErrPermission
	}

	process, err := approvedHost(offer)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)

	return serveHost(ctx, offer, process)
}

func approvedHost(offer winconsole.PipeLaunch) (windows.Handle, error) {
	host, err := winconsole.OpenConsoleHost()
	if err != nil {
		return 0, err
	}
	defer host.Close()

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
	defer peer.Close()

	listener, err := winconsole.ListenConsolePipeAt(offer.Path, peer)
	if err != nil {
		return err
	}
	defer listener.Close()

	pipe, err := listener.Accept(ctx)
	if err != nil {
		return err
	}

	return input.ServeAdministrativeWindow(ctx, pipe, func() bool {
		event, err := windows.WaitForSingleObject(process, 0)
		return err == nil && event == uint32(windows.WAIT_TIMEOUT)
	})
}
