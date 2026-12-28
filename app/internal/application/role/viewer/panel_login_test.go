//go:build freerdp && cgo

package viewer

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/signininput"
)

func TestPanelLoginInput(t *testing.T) {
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
