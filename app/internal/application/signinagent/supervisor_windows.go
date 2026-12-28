//go:build windows && amd64

package signinagent

import (
	"context"
	"errors"
	"io"
	"os"
	"sync"
	"time"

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

type streamAttachment struct {
	active       func() bool
	listener     *winconsole.PhysicalDesktopListener
	process, job windows.Handle
}

func attachDesktopStream(ctx context.Context, attachment streamAttachment) (io.ReadWriteCloser, error) {
	active, listener, process, job := attachment.active, attachment.listener, attachment.process, attachment.job
	pipe, err := listener.Accept(ctx, process)
	if err != nil {
		_ = windows.CloseHandle(job)

		return nil, err
	}

	stream := &captureStream{pipe: pipe, job: job, active: active, closed: make(chan struct{})}
	if err := ctx.Err(); err != nil {
		_ = stream.Close()

		return nil, err
	}

	if !active() {
		_ = stream.Close()

		return nil, os.ErrPermission
	}

	go func() {
		select {
		case <-ctx.Done():
			_ = stream.Close()
		case <-stream.closed:
		}
	}()

	return stream, nil
}

type captureStream struct {
	pipe     *winconsole.PhysicalDesktopPipe
	job      windows.Handle
	active   func() bool
	closed   chan struct{}
	close    sync.Once
	closeErr error
}

func (stream *captureStream) Read(chunk []byte) (int, error) {
	if !stream.active() {
		_ = stream.Close()

		return 0, os.ErrPermission
	}

	size, err := stream.pipe.Read(chunk)
	if !stream.active() {
		clear(chunk[:size])
		_ = stream.Close()

		return 0, os.ErrPermission
	}

	if err != nil {
		_ = stream.Close()
	}

	return size, err
}

func (stream *captureStream) Close() error {
	stream.close.Do(func() {
		stream.closeErr = errors.Join(windows.CloseHandle(stream.job), stream.pipe.Close())
		close(stream.closed)
	})

	return stream.closeErr
}

func (stream *captureStream) Write(chunk []byte) (int, error) {
	if !stream.active() {
		_ = stream.Close()

		return 0, os.ErrPermission
	}

	if err := stream.pipe.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return 0, err
	}

	return stream.pipe.Write(chunk)
}
