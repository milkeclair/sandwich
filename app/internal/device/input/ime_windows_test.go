//go:build windows && amd64

package input

import "testing"

func TestIMEOpen(t *testing.T) {
	if value, ok := imeRequest("IMEOn"); !ok || value != 1 {
		t.Fatal("日本語を選択できません")
	}
}

func TestIMEClose(t *testing.T) {
	if value, ok := imeRequest("IMEOff"); !ok || value != 0 {
		t.Fatal("英数を選択できません")
	}
}

func TestIMEUnrelated(t *testing.T) {
	if _, ok := imeRequest("KeyA"); ok {
		t.Fatal("通常キーがIME操作になりました")
	}
}

func TestIMERelease(t *testing.T) {
	var driver keyboard
	if !driver.apply(Event{Kind: keyEvent, Code: "IMEOn"}) {
		t.Fatal("解放時に再送しました")
	}
}

func TestFocusMoved(t *testing.T) {
	target := imeTarget{active: 1, focus: 2, window: 3}
	current := target

	current.focus = 4
	if target.matches(current) {
		t.Fatal("同じウィンドウ内の別の欄を操作")
	}
}

func TestFocusMissing(t *testing.T) {
	var target imeTarget
	if target.matches(imeTarget{}) {
		t.Fatal("入力先なしで送信")
	}
}

func TestIMEStable(t *testing.T) {
	target := imeTarget{active: 1, focus: 2, window: 3}
	if !target.matches(target) {
		t.Fatal("同じ入力欄に送信できません")
	}
}
