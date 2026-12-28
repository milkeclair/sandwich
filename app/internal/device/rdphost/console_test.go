//go:build windows

package rdphost

import (
	"errors"
	"testing"

	"golang.org/x/sys/windows"
)

func TestConsoleLogin(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSActive}}
	if !errors.Is(console(consoleIDs{before: 1, after: 1}, sessions), ErrSignedIn) {
		t.Fatal("現地でサインインした後も復旧できます")
	}
}

func TestRemoteLogin(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{
		{SessionID: 2, State: windows.WTSActive},
		{SessionID: 1, State: windows.WTSConnected},
	}
	ids := consoleIDs{before: 1, after: 1, user: func(id uint32) error {
		if id != 1 {
			t.Fatal("現地以外のセッションを照会しました")
		}

		return nil
	}}

	if err := console(ids, sessions); err != nil {
		t.Fatal("別のセッションのサインインを現地の操作として扱いました", err)
	}
}

func TestConsoleChange(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSConnected}}
	if !errors.Is(console(consoleIDs{before: 1, after: 2, user: func(uint32) error { return nil }}, sessions), ErrUnavailable) {
		t.Fatal("照会中に切り替わった画面で復旧できます")
	}
}

func TestConsoleMissing(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 2, State: windows.WTSConnected}}
	if !errors.Is(console(consoleIDs{before: 1, after: 1}, sessions), ErrUnavailable) {
		t.Fatal("現地の画面が見つからないときも復旧できます")
	}
}

func TestConsoleDetached(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: ^uint32(0), State: windows.WTSConnected}}
	if !errors.Is(console(consoleIDs{before: ^uint32(0), after: ^uint32(0)}, sessions), ErrUnavailable) {
		t.Fatal("画面の切り離し中も復旧できます")
	}
}

func TestConsoleStarting(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSInit}}
	if !errors.Is(console(consoleIDs{before: 1, after: 1}, sessions), ErrUnavailable) {
		t.Fatal("初期化中に復旧できます")
	}
}

func TestConnectedUser(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSConnected}}
	ids := consoleIDs{before: 1, after: 1, user: func(uint32) error { return ErrSignedIn }}

	if !errors.Is(console(ids, sessions), ErrSignedIn) {
		t.Fatal("ユーザーのいる画面で復旧を許可しました")
	}
}

func TestUserUnavailable(t *testing.T) {
	sessions := []windows.WTS_SESSION_INFO{{SessionID: 1, State: windows.WTSConnected}}
	ids := consoleIDs{before: 1, after: 1, user: func(uint32) error { return ErrUnavailable }}

	if !errors.Is(console(ids, sessions), ErrUnavailable) {
		t.Fatal("ユーザーの照会失敗を空の画面と判定しました")
	}
}
