//go:build windows && amd64

package signinagent

import (
	"context"
	"io"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

// LaunchCapture は許可済みの復旧要求を受けた監督サービスが、映像取得のために使う。
// 呼び出し側は取得元とは別に復旧相手を照合し、映像を通信担当へ引き渡す。
func LaunchCapture(ctx context.Context) (io.ReadWriteCloser, error) {
	session := windows.WTSGetActiveConsoleSessionId()

	return launchDesktopCapture(ctx, desktopCapture{
		session: session,
		active:  func() bool { return winconsole.IsLoginSession(session) },
		listen:  winconsole.ListenConsoleLogin,
		args:    winconsole.PipeLaunch.Args,
	})
}

// LaunchConsentCapture starts a worker only while the explicit consent grant and its logon are current.
func LaunchConsentCapture(ctx context.Context, logon winconsole.PhysicalLogon, approved func() bool) (io.ReadWriteCloser, error) {
	if approved == nil || logon.Session == 0 || logon.Started == 0 {
		return nil, os.ErrPermission
	}

	return launchDesktopCapture(ctx, desktopCapture{
		session: logon.Session,
		active: func() bool {
			if !approved() {
				return false
			}

			current, known := winconsole.CurrentPhysicalLogon()

			return logon.Matches(current, known)
		},
		listen: func() (*winconsole.PhysicalDesktopListener, error) {
			return winconsole.ListenPhysicalConsent(logon, approved)
		},
		args: func(pipe winconsole.PipeLaunch) []string {
			launch := winconsole.ConsentLaunch{Logon: logon, Pipe: pipe}

			return append([]string{winconsole.PhysicalConsentFlag}, launch.Args()...)
		},
	})
}

type desktopCapture struct {
	session uint32
	active  func() bool
	listen  func() (*winconsole.PhysicalDesktopListener, error)
	args    func(winconsole.PipeLaunch) []string
}

func launchDesktopCapture(ctx context.Context, capture desktopCapture) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if !winconsole.InServiceSession() {
		return nil, os.ErrPermission
	}

	service, err := winconsole.OpenServiceImage()
	if err != nil {
		return nil, err
	}

	defer func() { _ = service.Close() }()

	if !service.MatchesProcess(windows.CurrentProcess()) {
		return nil, os.ErrPermission
	}

	if !capture.active() {
		return nil, os.ErrPermission
	}

	listener, err := capture.listen()
	if err != nil {
		return nil, err
	}

	defer func() { _ = listener.Close() }()

	return startDesktopStream(ctx, capture, listener)
}

func startDesktopStream(ctx context.Context, capture desktopCapture, listener *winconsole.PhysicalDesktopListener) (io.ReadWriteCloser, error) {
	worker, err := winconsole.OpenCaptureImage()
	if err != nil {
		return nil, err
	}

	defer func() { _ = worker.Close() }()

	started, err := winconsole.ProcessStartTime(windows.CurrentProcess())
	if err != nil {
		return nil, err
	}

	launch := winconsole.PipeLaunch{PID: windows.GetCurrentProcessId(), Started: started, Path: listener.Path()}

	process, job, err := startCaptureProcess(ctx, capture, workerCommand{path: worker.Path(), args: capture.args(launch)})
	if err != nil {
		return nil, err
	}

	defer func() { _ = windows.CloseHandle(process) }()

	return attachDesktopStream(ctx, streamAttachment{active: capture.active, listener: listener, process: process, job: job})
}
