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
