package winconsole

import "testing"

func TestInteractiveDesktop(t *testing.T) {
	normal := desktopScope{station: "WinSta0", thread: "Default", input: "Default"}
	if !normal.interactive() {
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
		if scope.interactive() {
			t.Fatalf("通常デスクトップ以外に入力を許可した: %+v", scope)
		}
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
	if sameConsole(0xffffffff, 0xffffffff) {
		t.Fatal("セッション未確定のまま共有を許可した")
	}
}
