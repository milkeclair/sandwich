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
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !winconsole.InPhysicalSignInServiceSession() {
		return nil, os.ErrPermission
	}
	service, err := winconsole.OpenPhysicalSignInServiceImage()
	if err != nil {
		return nil, err
	}
	defer service.Close()
	if !service.MatchesProcess(windows.CurrentProcess()) {
		return nil, os.ErrPermission
	}

	session := windows.WTSGetActiveConsoleSessionId()
	if !winconsole.IsPhysicalSignInSession(session) {
		return nil, os.ErrPermission
	}
	listener, err := winconsole.ListenPhysicalSignIn()
	if err != nil {
		return nil, err
	}
	defer listener.Close()
	worker, err := winconsole.OpenPhysicalSignInCaptureImage()
	if err != nil {
		return nil, err
	}
	defer worker.Close()

	started, err := winconsole.ProcessStartTime(windows.CurrentProcess())
	if err != nil {
		return nil, err
	}
	launch := winconsole.PipeLaunch{PID: windows.GetCurrentProcessId(), Started: started, Path: listener.Path()}
	process, job, err := startCaptureProcess(ctx, session, worker.Path(), launch)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(process)
	pipe, err := listener.Accept(ctx, process)
	if err != nil {
		_ = windows.CloseHandle(job)
		return nil, err
	}
	stream := &captureStream{pipe: pipe, job: job, session: session, closed: make(chan struct{})}
	if err := ctx.Err(); err != nil {
		_ = stream.Close()
		return nil, err
	}
	if !winconsole.IsPhysicalSignInSession(session) {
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
	session  uint32
	closed   chan struct{}
	close    sync.Once
	closeErr error
}

func (stream *captureStream) Read(data []byte) (int, error) {
	if !winconsole.IsPhysicalSignInSession(stream.session) {
		_ = stream.Close()
		return 0, os.ErrPermission
	}
	size, err := stream.pipe.Read(data)
	if !winconsole.IsPhysicalSignInSession(stream.session) {
		clear(data[:size])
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

func (stream *captureStream) Write(data []byte) (int, error) {
	if !winconsole.IsPhysicalSignInSession(stream.session) {
		_ = stream.Close()
		return 0, os.ErrPermission
	}
	if err := stream.pipe.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return 0, err
	}
	return stream.pipe.Write(data)
}
