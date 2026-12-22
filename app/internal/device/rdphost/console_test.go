//go:build windows

package rdphost

import (
	"errors"
	"testing"

	"golang.org/x/sys/windows"
)

func TestConsoleLogin(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSActive}}
	if !errors.Is(console(1, sessions, 1), ErrSignedIn) {
		t.Fatal("現地でサインインした後も復旧できます")
	}
}

func TestRemoteLogin(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{
		{SessionID: 2, State: windows.WTSActive},
		{SessionID: 1, State: windows.WTSConnected},
	}
	if err := console(1, sessions, 1); err != nil {
		t.Fatal("別のセッションのサインインを現地の操作として扱いました", err)
	}
}

func TestConsoleChange(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSConnected}}
	if !errors.Is(console(1, sessions, 2), ErrUnavailable) {
		t.Fatal("照会中に切り替わった画面で復旧できます")
	}
}

func TestConsoleMissing(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 2, State: windows.WTSConnected}}
	if !errors.Is(console(1, sessions, 1), ErrUnavailable) {
		t.Fatal("現地の画面が見つからないときも復旧できます")
	}
}

func TestConsoleDetached(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: ^uint32(0), State: windows.WTSConnected}}
	if !errors.Is(console(^uint32(0), sessions, ^uint32(0)), ErrUnavailable) {
		t.Fatal("画面の切り離し中も復旧できます")
	}
}

func TestConsoleStarting(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSInit}}
	if !errors.Is(console(1, sessions, 1), ErrUnavailable) {
		t.Fatal("初期化中に復旧できます")
	}
}
