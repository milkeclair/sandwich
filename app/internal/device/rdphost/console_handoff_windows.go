//go:build windows

package rdphost

import (
	"context"
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	wtsAPI         = windows.NewLazySystemDLL("wtsapi32.dll")
	connectSession = wtsAPI.NewProc("WTSConnectSessionW")
	querySession   = wtsAPI.NewProc("WTSQuerySessionInformationW")
)

const (
	wtsConnectState       = 8
	wtsClientProtocolType = 16
	rdpProtocol           = 2
)

// PrepareHandoff は自プロセスが動く認証済みの RDP セッションと、未使用の物理コンソールを照合する。
func PrepareHandoff() (ConsoleHandoff, error) {
	var remote uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &remote) != nil {
		return ConsoleHandoff{}, ErrConsoleHandoff
	}

	handoff, err := handoffSessions(remote, windows.WTSGetActiveConsoleSessionId())
	if err != nil {
		return ConsoleHandoff{}, err
	}

	if !handoff.ready() {
		return ConsoleHandoff{}, ErrConsoleHandoff
	}

	return handoff, nil
}

func (h ConsoleHandoff) ready() bool {
	protocol, supported := sessionValue[uint16](h.remote, wtsClientProtocolType)
	state, connected := sessionValue[uint32](h.remote, wtsConnectState)

	return supported && protocol == rdpProtocol && connected && state == windows.WTSActive &&
		consoleUser(h.console) == nil && windows.WTSGetActiveConsoleSessionId() == h.console
}

// Move は通常接続の準備完了後にだけ呼び、元のセッションがコンソールに付いたことを待つ。
func (h ConsoleHandoff) Move(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	current, err := PrepareHandoff()
	if err != nil || current != h {
		return ErrConsoleHandoff
	}

	// 自プロセスと同じアカウントのセッションだけが対象。パスワードは受け取らない。
	var empty uint16

	ok, _, callErr := connectSession.Call(
		uintptr(h.remote), uintptr(h.console), uintptr(unsafe.Pointer(&empty)), 0,
	)
	if ok == 0 {
		return errors.Join(ErrConsoleHandoff, callErr)
	}

	return h.await(ctx, windows.WTSGetActiveConsoleSessionId)
}

func sessionValue[T uint16 | uint32](session uint32, info uintptr) (T, bool) {
	var value T

	var (
		buffer *T
		size   uint32
	)

	ok, _, _ := querySession.Call(0, uintptr(session), info, uintptr(unsafe.Pointer(&buffer)), uintptr(unsafe.Pointer(&size)))
	if buffer != nil {
		defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(buffer)))
	}

	if ok == 0 || buffer == nil || uintptr(size) != unsafe.Sizeof(value) {
		return value, false
	}

	return *buffer, true
}
