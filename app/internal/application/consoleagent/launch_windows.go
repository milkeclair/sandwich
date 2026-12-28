//go:build windows && amd64

package consoleagent

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

// Launch は現地の承認フローからだけ使用する。Windows が昇格を承認するまで入力路を開かない。
func Launch(ctx context.Context, approved func() bool) (*Channel, error) {
	if ctx.Err() != nil || approved == nil || !approved() || !winconsole.OnDefaultDesktop() {
		return nil, os.ErrPermission
	}

	helper, err := openLaunchImages()
	if err != nil {
		return nil, err
	}

	defer func() { _ = helper.Close() }()

	started, err := winconsole.ProcessStartTime(windows.CurrentProcess())
	if err != nil {
		return nil, err
	}

	offer := winconsole.PipeLaunch{PID: windows.GetCurrentProcessId(), Started: started, Path: winconsole.NewConsolePath()}

	return launchApprovedHelper(ctx, helperLaunch{approved: approved, helper: helper, offer: offer})
}

type helperLaunch struct {
	approved func() bool
	helper   *winconsole.ConsoleImage
	offer    winconsole.PipeLaunch
}

func launchApprovedHelper(ctx context.Context, launch helperLaunch) (*Channel, error) {
	approved, helper, offer := launch.approved, launch.helper, launch.offer
	if ctx.Err() != nil || !approved() {
		return nil, os.ErrPermission
	}

	process, err := elevate(helper.Path(), offer)
	if err != nil {
		return nil, err
	}

	defer func() { _ = windows.CloseHandle(process) }()

	if ctx.Err() != nil || !approved() || !helper.MatchesProcess(process) {
		return nil, os.ErrPermission
	}

	return connectHelper(ctx, helperEndpoint{path: offer.Path, process: process, approved: approved})
}

func openLaunchImages() (*winconsole.ConsoleImage, error) {
	host, err := winconsole.OpenConsoleHost()
	if err != nil {
		return nil, err
	}

	defer func() { _ = host.Close() }()

	if !host.MatchesProcess(windows.CurrentProcess()) {
		return nil, os.ErrPermission
	}

	return winconsole.OpenConsoleHelper()
}

type helperEndpoint struct {
	path     string
	process  windows.Handle
	approved func() bool
}

func connectHelper(ctx context.Context, endpoint helperEndpoint) (*Channel, error) {
	path, process, approved := endpoint.path, endpoint.process, endpoint.approved

	peer, err := winconsole.PinConsolePeer(process)
	if err != nil {
		return nil, err
	}

	const timeout = 10 * time.Second
	dial, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	pipe, err := dialHelper(dial, hostRequest{path: path, peer: peer, approved: approved})
	if err != nil {
		_ = peer.Close()

		return nil, err
	}

	live, stop := context.WithCancel(ctx)
	channel := &Channel{pipe: pipe, peer: peer, ctx: live, cancel: stop, approved: approved, consent: connectConsentRelay(path, process)}
	go func() {
		<-live.Done()
		_ = channel.Close()
	}()

	return channel, nil
}

func dialHelper(ctx context.Context, request hostRequest) (*winconsole.ConsolePipe, error) {
	path, peer, approved := request.path, request.peer, request.approved
	const interval = 50 * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for ctx.Err() == nil && approved() {
		pipe, err := winconsole.DialConsolePipe(path, peer)
		if err == nil {
			if ctx.Err() != nil || !approved() {
				_ = pipe.Close()

				return nil, os.ErrPermission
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

	return nil, os.ErrPermission
}
