//go:build linux && !android

package wayvnc

import (
	"errors"
	"math"
	"net"
	"os"

	"golang.org/x/sys/unix"
)

// PIDの再利用やソケットの継承があっても、元の接続相手の終了を検出する。
func peerProcess(conn net.Conn) (*os.File, error) {
	socket, ok := conn.(*net.UnixConn)
	if !ok {
		return nil, os.ErrInvalid
	}

	raw, err := socket.SyscallConn()
	if err != nil {
		return nil, err
	}

	var descriptor int
	var lookup error

	if err := raw.Control(func(fd uintptr) {
		descriptor, lookup = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_PEERPIDFD)
	}); err != nil {
		return nil, err
	}

	if lookup != nil {
		return nil, lookup
	}

	return processFile(descriptor)
}

func processFile(descriptor int) (*os.File, error) {
	if err := unix.SetNonblock(descriptor, true); err != nil {
		_ = unix.Close(descriptor)

		return nil, err
	}

	file := os.NewFile(uintptr(descriptor), "pidfd")
	if exited(uintptr(descriptor)) {
		_ = file.Close()

		return nil, os.ErrProcessDone
	}

	return file, nil
}

// pidfdは終了を読み取り可能として通知するが、通常のファイルのように読めない。
func exited(fd uintptr) bool {
	if fd > math.MaxInt32 {
		return true
	}

	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	for {
		count, err := unix.Poll(fds, 0)
		if !errors.Is(err, unix.EINTR) {
			return err != nil || count != 0
		}
	}
}

func (conn *guarded) watchExit() {
	defer func() { _ = conn.Close() }()

	if waitExit(conn.process) == nil {
		conn.socket.retired.Store(true)
	}
}

func waitExit(process *os.File) error {
	raw, err := process.SyscallConn()
	if err != nil {
		return err
	}

	return raw.Read(exited)
}
