package host

import (
	"image"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func displays() selection {
	return selection{Layout: capture.Layout{{ID: 1, Bounds: image.Rect(0, 0, 1920, 1080)}, {ID: 2, Bounds: image.Rect(-1920, 0, 0, 1080)}}}
}

func TestSwitch(t *testing.T) {
	s := displays()
	if !s.change(command{Screen: 1}) {
		t.Fatal("切替失敗")
	}
	e, ok := s.event(command{Generation: 1, Kind: "move"})
	if !ok || e.X != -1920 {
		t.Fatal(e)
	}
}

func TestStale(t *testing.T) {
	s := displays()
	s.change(command{Screen: 1})
	if _, ok := s.event(command{Kind: "button", Down: true}); ok {
		t.Fatal("旧画面の入力")
	}
}

func TestInvalid(t *testing.T) {
	s := displays()
	if s.change(command{Screen: 2}) {
		t.Fatal("画面番号が範囲外")
	}
}

func TestRemoteApproval(t *testing.T) {
	if _, ok := displays().event(command{Kind: "allow"}); ok {
		t.Fatal("遠隔からの許可要求")
	}
}

func TestSelectedMonitor(t *testing.T) {
	s := displays()
	s.change(command{Screen: 1})
	e, ok := s.event(command{Kind: "key", Generation: 1, Screen: 0, Down: true})
	if !ok || e.Monitor != 2 {
		t.Fatal("ホスト側の選択画面と異なる")
	}
}

func TestPointerTarget(t *testing.T) {
	view := displays()
	view.change(command{Screen: 1})
	event, ok := view.event(command{Kind: "button", Generation: 1, Down: true})
	if !ok || event.Monitor != 2 {
		t.Fatal(event)
	}
}

func TestRemoteFocus(t *testing.T) {
	if _, ok := displays().event(command{Kind: "focus"}); ok {
		t.Fatal("遠隔から直接フォーカスを指定できた")
	}
}
