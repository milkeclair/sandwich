//go:build windows && amd64

package winconsole

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const pipeClientAccess = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.FILE_READ_ATTRIBUTES | windows.SYNCHRONIZE

// ConsoleListener は承認済みの相手を一度だけ待ち受ける。
type ConsoleListener struct {
	mu     sync.Mutex
	handle windows.Handle
	peer   *ConsolePeer
	path   string
}

func ListenConsolePipe(peer *ConsolePeer) (*ConsoleListener, error) {
	return ListenConsolePipeAt(NewConsolePipePath(), peer)
}

func NewConsolePipePath() string {
	return newPipePath(pipePrefix)
}

func newPipePath(prefix string) string {
	var nonce [pipeNonceSize]byte
	rand.Read(nonce[:])

	return prefix + hex.EncodeToString(nonce[:])
}

func ListenConsolePipeAt(path string, peer *ConsolePeer) (*ConsoleListener, error) {
	if peer == nil || !IsLocalConsolePipePath(path) || !windows.GetCurrentProcessToken().IsElevated() || !OnDefaultDesktop() {
		return nil, os.ErrPermission
	}

	logon := peer.activeLogon()
	if logon == "" {
		return nil, os.ErrPermission
	}

	handle, err := createLocalPipe(path, logon)
	if err != nil {
		return nil, err
	}

	return &ConsoleListener{handle: handle, peer: peer, path: path}, nil
}

func createLocalPipe(path, logon string) (windows.Handle, error) {
	// クライアントには FILE_CREATE_PIPE_INSTANCE を含む GENERIC_WRITE を与えない。
	dacl := fmt.Sprintf("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;%#x;;;%s)", pipeClientAccess, logon)

	return createProtectedPipe(path, dacl)
}

func createProtectedPipe(path, dacl string) (windows.Handle, error) {
	descriptor, err := windows.SecurityDescriptorFromString(dacl)
	if err != nil {
		return 0, err
	}

	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	attributes := windows.SecurityAttributes{SecurityDescriptor: descriptor}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	const mode = windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_REJECT_REMOTE_CLIENTS
	const access uint32 = windows.PIPE_ACCESS_DUPLEX | windows.FILE_FLAG_FIRST_PIPE_INSTANCE | windows.FILE_FLAG_OVERLAPPED

	const bufferSize = 4096

	return windows.CreateNamedPipe(name, access, mode, 1, bufferSize, bufferSize, 0, &attributes)
}

func (listener *ConsoleListener) Path() string { return listener.path }

func (listener *ConsoleListener) Close() error {
	handle := listener.take()
	if handle == 0 {
		return nil
	}

	return windows.CloseHandle(handle)
}

func (listener *ConsoleListener) take() windows.Handle {
	listener.mu.Lock()
	defer listener.mu.Unlock()

	handle := listener.handle
	listener.handle = 0

	return handle
}

func (listener *ConsoleListener) Accept(ctx context.Context) (*ConsolePipe, error) {
	handle := listener.take()
	if handle == 0 {
		return nil, os.ErrClosed
	}

	if err := acceptLocalPipe(ctx, handle); err != nil {
		_ = windows.CloseHandle(handle)

		return nil, err
	}

	return bindConsolePipe(handle, listener.peer.CheckClient)
}

func acceptLocalPipe(ctx context.Context, handle windows.Handle) error {
	const acceptTimeout = 10 * time.Second
	ctx, cancel := context.WithTimeout(ctx, acceptTimeout)
	defer cancel()

	if err := ctx.Err(); err != nil {
		return err
	}

	return connectLocalPipe(ctx, handle)
}

func connectLocalPipe(ctx context.Context, handle windows.Handle) error {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}

	defer func() { _ = windows.CloseHandle(event) }()

	operation := &windows.Overlapped{HEvent: event}
	var pin runtime.Pinner
	pin.Pin(operation)
	defer pin.Unpin()

	err = windows.ConnectNamedPipe(handle, operation)
	switch {
	case err == nil || errors.Is(err, windows.ERROR_PIPE_CONNECTED):
		return ctx.Err()
	case errors.Is(err, windows.ERROR_IO_PENDING):
		return waitPipeConnect(ctx, handle, operation)
	default:
		return err
	}
}

func waitPipeConnect(ctx context.Context, handle windows.Handle, operation *windows.Overlapped) error {
	cancelled := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = windows.CancelIoEx(handle, operation)
		close(cancelled)
	})

	var count uint32
	err := windows.GetOverlappedResult(handle, operation, &count, true)

	if !stop() {
		<-cancelled
	}

	if failure := ctx.Err(); failure != nil {
		return failure
	}

	return err
}

func DialConsolePipe(path string, peer *ConsolePeer) (*ConsolePipe, error) {
	if peer == nil || !IsLocalConsolePipePath(path) || !OnDefaultDesktop() {
		return nil, os.ErrPermission
	}

	handle, err := dialLocalPipe(path, pipeClientAccess)
	if err != nil {
		return nil, err
	}

	return bindConsolePipe(handle, peer.CheckServer)
}

func dialLocalPipe(path string, access uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	const flags = windows.FILE_FLAG_OVERLAPPED | windows.SECURITY_SQOS_PRESENT | windows.SECURITY_IDENTIFICATION

	return windows.CreateFile(name, access, 0, nil, windows.OPEN_EXISTING, flags, 0)
}
