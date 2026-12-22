//go:build darwin && !ios && cgo

package input

import "testing"

func TestLocalConsole(t *testing.T) {
	screen := console{owner: 501, active: true, loggedIn: true}
	if !screen.matches(501) {
		t.Fatal("ログインした本人の画面を拒否した")
	}
}

func TestPendingConsole(t *testing.T) {
	screen := console{owner: 501, active: true}
	if screen.matches(501) {
		t.Fatal("ログイン完了前に入力を許可した")
	}
}

func TestSwitchedConsole(t *testing.T) {
	screen := console{owner: 502, active: true, loggedIn: true}
	if screen.matches(501) {
		t.Fatal("別の利用者の画面に入力を許可した")
	}
}

func TestUnknownOwner(t *testing.T) {
	screen := console{owner: -1, active: true, loggedIn: true}
	if screen.matches(501) {
		t.Fatal("利用者を確認できない画面に入力を許可した")
	}
}

func TestLockedConsole(t *testing.T) {
	screen := console{owner: 501, active: true, loggedIn: true, locked: true}
	if screen.matches(501) {
		t.Fatal("ロック中に入力を許可した")
	}
}

func TestInactiveConsole(t *testing.T) {
	screen := console{owner: 501, loggedIn: true}
	if screen.matches(501) {
		t.Fatal("表示されていない画面に入力を許可した")
	}
}
