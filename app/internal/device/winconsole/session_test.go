//go:build windows && amd64

package winconsole

import "testing"

func TestInteractiveDesktop(t *testing.T) {
	normal := desktopScope{station: "WinSta0", thread: "Default", input: "Default"}
	if !normal.onDesktop("Default") || normal.onDesktop("Winlogon") {
		t.Fatal("現地の通常デスクトップを拒否した")
	}
}

func TestRejectOtherDesktop(t *testing.T) {
	for _, scope := range []desktopScope{
		{station: "Service", thread: "Default", input: "Default"},
		{station: "WinSta0", thread: "Other", input: "Default"},
		{station: "WinSta0", thread: "Default", input: "Winlogon"},
		{station: "WinSta0", thread: "Default"},
	} {
		if scope.onDesktop("Default") || scope.onDesktop("Winlogon") {
			t.Fatalf("通常デスクトップ以外に入力を許可した: %+v", scope)
		}
	}
}

func TestDesktopThread(t *testing.T) {
	secure := desktopScope{station: "WinSta0", thread: "Winlogon", input: "Winlogon"}
	if !secure.onDesktop("Winlogon") || secure.onDesktop("Default") {
		t.Fatal("通常デスクトップと Winlogon を区別できなかった")
	}

	secure.station = "Service"
	if secure.onDesktop("Winlogon") {
		t.Fatal("非対話ウィンドウステーションを許可した")
	}
}

func TestCurrentConsole(t *testing.T) {
	if !sameConsole(3, 3) {
		t.Fatal("使用中のセッションを拒否した")
	}
}

func TestPreviousConsole(t *testing.T) {
	if sameConsole(3, 4) {
		t.Fatal("元の利用者のセッションで共有を継続した")
	}
}

func TestDetachedConsole(t *testing.T) {
	if sameConsole(0xffffffff, 0xffffffff) || sameConsole(0, 0) {
		t.Fatal("セッション未確定のまま共有を許可した")
	}
}

func TestSessionUserState(t *testing.T) {
	for _, test := range []struct {
		name           []uint16
		present, known bool
	}{
		{name: []uint16{0}, known: true},
		{name: []uint16{'a', 0}, present: true, known: true},
		{name: []uint16{'a'}},
		{name: []uint16{0, 'a', 0}},
		{},
	} {
		present, known := sessionUserState(test.name)
		if present != test.present || known != test.known {
			t.Errorf("応答 %v: ユーザー有無 %t、照合成功 %t", test.name, present, known)
		}
	}
}
