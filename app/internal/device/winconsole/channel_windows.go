//go:build windows && amd64

package winconsole

import (
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// ConsolePipe はコンソールの相手を照合したローカルパイプ。
type ConsolePipe struct {
	file  *os.File
	check func(windows.Handle) bool
	scope func() bool
}

func bindConsolePipe(handle windows.Handle, check func(windows.Handle) bool) (*ConsolePipe, error) {
	return bindScopedPipe(handle, pipePolicy{check: check, scope: OnDefaultDesktop})
}

type pipePolicy struct {
	check func(windows.Handle) bool
	scope func() bool
}

func bindScopedPipe(handle windows.Handle, policy pipePolicy) (*ConsolePipe, error) {
	check, scope := policy.check, policy.scope
	if !scope() || !check(handle) {
		_ = windows.CloseHandle(handle)

		return nil, os.ErrPermission
	}

	file := os.NewFile(uintptr(handle), "sandwich-console-pipe")
	if file == nil {
		_ = windows.CloseHandle(handle)

		return nil, os.ErrInvalid
	}

	return &ConsolePipe{file: file, check: check, scope: scope}, nil
}

func (pipe *ConsolePipe) Close() error { return pipe.file.Close() }

func (pipe *ConsolePipe) SetDeadline(deadline time.Time) error {
	return pipe.file.SetDeadline(deadline)
}

func (pipe *ConsolePipe) SetWriteDeadline(deadline time.Time) error {
	return pipe.file.SetWriteDeadline(deadline)
}

func (pipe *ConsolePipe) Read(chunk []byte) (int, error) {
	if err := pipe.verify(); err != nil {
		return 0, err
	}

	size, err := pipe.file.Read(chunk)
	if failure := pipe.verify(); failure != nil {
		clear(chunk[:size])

		return 0, failure
	}

	return size, err
}

func (pipe *ConsolePipe) Write(chunk []byte) (int, error) {
	if err := pipe.verify(); err != nil {
		return 0, err
	}

	return pipe.file.Write(chunk)
}

func (pipe *ConsolePipe) verify() error {
	if !pipe.scope() {
		return os.ErrPermission
	}

	raw, err := pipe.file.SyscallConn()
	if err != nil {
		return err
	}

	var allowed bool

	if err := raw.Control(func(handle uintptr) {
		allowed = pipe.check(windows.Handle(handle))
	}); err != nil {
		return err
	}

	if !allowed {
		return os.ErrPermission
	}

	return nil
}
