//go:build windows && amd64

package input

import "testing"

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
