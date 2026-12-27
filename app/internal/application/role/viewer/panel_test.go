//go:build freerdp && cgo

package viewer

import (
	"context"
	"image"
	"io"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

const panelID = "11111111-2222-4333-8444-555555555555"

func TestPanelAcceptsSignInActionOnlyForShownFrame(t *testing.T) {
	panel := NewPanel(panelID)
	queue := make(chan signininput.Action, inputWindow)
	panel.signIn = queue
	panel.sent = 1
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"signin","generation":1,"signIn":{"kind":"text","text":"@"}}`)
	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"shown","generation":1}`)
	panel.Handle(`{"id":"` + panelID + `","seq":3,"kind":"signin","generation":2,"signIn":{"kind":"key","code":"Enter"}}`)
	panel.Handle(`{"id":"` + panelID + `","seq":4,"kind":"key","generation":1,"code":"KeyA","down":true}`)
	panel.Handle(`{"id":"` + panelID + `","seq":5,"kind":"signin","generation":1,"signIn":{"kind":"text","text":"@"}}`)

	if len(panel.inputs) != 0 || len(queue) != 1 || (<-queue).Text != "@" {
		t.Fatal("描画済みサインイン画面の専用入力だけを受け入れられなかった")
	}

	panel.Handle(`{"id":"` + panelID + `","seq":6,"kind":"stop"}`)
	panel.Handle(`{"id":"` + panelID + `","seq":7,"kind":"signin","generation":1,"signIn":{"kind":"key","code":"Enter"}}`)

	if _, open := <-queue; open {
		t.Fatal("切断後もサインイン入力が残っていた")
	}
}

func TestPanelOrder(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 3
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":3}`)
	panel.Handle(`{"id":"` + panelID + `","seq":3,"kind":"key","code":"KeyA","generation":3,"down":false}`)
	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"key","code":"KeyA","generation":3,"down":true}`)

	if len(panel.inputs) != 2 || !(<-panel.inputs).Event.Down || (<-panel.inputs).Event.Down {
		t.Fatal("押下と解放の順序が異なります")
	}
}

func TestPanelBeforeDraw(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 2
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"button","generation":2,"down":true}`)

	if len(panel.inputs) != 0 {
		t.Fatal("未描画の画面に入力されました")
	}
}

func TestPanelResize(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 2
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":2}`)
	panel.sent = 3
	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"move","x":1,"y":3,"generation":2}`)

	if len(panel.inputs) != 0 {
		t.Fatal("変更前の画面への移動を受け取りました")
	}
}

func TestPanelPrevious(t *testing.T) {
	panel := NewPanel(panelID)
	panel.Handle(`{"id":"11111111-2222-4333-8444-555555555557","seq":1,"kind":"stop"}`)
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"next"}`)

	if len(panel.request) != 1 {
		t.Fatal("別の接続の終了で停止しました")
	}
}

func TestPanelStop(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 2
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":2}`)
	panel.Handle(`{"id":"` + panelID + `","seq":3,"kind":"stop"}`)
	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"key","code":"KeyB","generation":2,"down":true}`)

	if len(panel.inputs) != 0 {
		t.Fatal("終了後の操作が残っています")
	}
}

func TestPanelPressure(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 2
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":2}`)

	for len(panel.inputs) < cap(panel.inputs) {
		panel.inputs <- Command{}
	}

	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"key","code":"KeyB","generation":2,"down":false}`)

	if !panel.closed {
		t.Fatal("キーの解放を送れないまま接続を続けています")
	}
}

func TestPanelDraw(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	panel := NewPanel(panelID)
	panel.cancel = cancel
	desk := NewDesktop()
	desk.frames <- &rdp.Screen{Generation: 4, RGBA: image.NewRGBA(image.Rect(0, 0, 247, 123))}
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"next"}`)
	panel.render(ctx, desk, func(Picture) {
		panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"shown","generation":4}`)
		panel.Handle(`{"id":"` + panelID + `","seq":3,"kind":"wheel","generation":4,"y":-120}`)
		panel.Close()
	})

	if len(panel.inputs) != 1 || (<-panel.inputs).Event.Y != -120 {
		t.Fatal("描画後のホイール操作が届きません")
	}
}

func TestPanelGap(t *testing.T) {
	panel := NewPanel(panelID)
	panel.Handle(`{"id":"` + panelID + `","seq":33,"kind":"next"}`)

	if !panel.closed {
		t.Fatal("順序を復元できない入力を受け付けました")
	}
}

func TestPanelHandoff(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 1
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":1}`)
	panel.Close()

	if !panel.CanResume(io.EOF) {
		t.Fatal("表示後の通信終了を判別できません")
	}
}

func TestPanelCancelled(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 1
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":1}`)
	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"stop"}`)

	if panel.CanResume(io.EOF) {
		t.Fatal("手動で終了した画面から再接続します")
	}
}

func TestPanelNoFrame(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 1
	panel.Close()

	if panel.CanResume(io.ErrUnexpectedEOF) {
		t.Fatal("表示前に再接続します")
	}
}

func TestStopAfterClose(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 1
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":1}`)
	panel.Close()
	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"stop"}`)

	if panel.CanResume(io.EOF) {
		t.Fatal("通信終了と重なった手動切断が無視されました")
	}
}

func TestGapBeforeEOF(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 1
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":1}`)
	panel.Handle(`{"id":"` + panelID + `","seq":34,"kind":"next"}`)

	if panel.CanResume(io.ErrUnexpectedEOF) {
		t.Fatal("入力順を復元できず停止した画面で再接続を許可しました")
	}
}

func TestStaleStop(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 1
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":1}`)
	panel.Close()
	panel.Handle(`{"id":"11111111-2222-4333-8444-555555555557","seq":2,"kind":"stop"}`)

	if !panel.CanResume(io.EOF) {
		t.Fatal("別の画面の手動切断で通常画面への移行を中止しました")
	}
}

func TestPressureBeforeEOF(t *testing.T) {
	panel := NewPanel(panelID)
	panel.sent = 1
	panel.Handle(`{"id":"` + panelID + `","seq":1,"kind":"shown","generation":1}`)

	for len(panel.inputs) < cap(panel.inputs) {
		panel.inputs <- Command{}
	}

	panel.Handle(`{"id":"` + panelID + `","seq":2,"kind":"key","code":"KeyB","generation":1,"down":false}`)

	if panel.CanResume(io.EOF) {
		t.Fatal("解放を送れずに停止した画面で再接続を許可しました")
	}
}
