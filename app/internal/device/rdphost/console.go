//go:build windows

package rdphost

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Console は現地の画面がサインイン待ちのときだけ復旧を受け付ける。
func Console() error {
	sessionID := windows.WTSGetActiveConsoleSessionId()
	var sessions *windows.WTS_SESSION_INFO

	var count uint32
	if windows.WTSEnumerateSessions(0, 0, 1, &sessions, &count) != nil || sessions == nil {
		return ErrUnavailable
	}

	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(sessions)))

	check := consoleIDs{before: sessionID, after: windows.WTSGetActiveConsoleSessionId(), user: consoleUser}
	err := console(check, unsafe.Slice(sessions, count))

	if sessionID != windows.WTSGetActiveConsoleSessionId() {
		return ErrUnavailable
	}

	return err
}

type consoleIDs struct {
	before, after uint32
	user          func(uint32) error
}

func console(ids consoleIDs, sessions []windows.WTS_SESSION_INFO) error {
	before, after := ids.before, ids.after
	if before == 0 || before == ^uint32(0) || before != after {
		return ErrUnavailable
	}

	for _, session := range sessions {
		// RDP側のサインインで、復旧に使っている通信自体を切らない。
		if session.SessionID != before {
			continue
		}

		switch session.State {
		case windows.WTSActive:
			return ErrSignedIn
		case windows.WTSConnected:
			if ids.user == nil {
				return ErrUnavailable
			}

			return ids.user(before)
		default:
			return ErrUnavailable
		}
	}

	return ErrUnavailable
}
