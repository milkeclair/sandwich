//go:build freerdp && cgo

package main

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func (desktop *runtimeState) bindDesktop() {
	signals := desktop.host.Signals
	signals.ViewRDP = func(nonce string, link *peer.Link) {
		desktop.lock.Lock()
		win := desktop.window
		desktop.lock.Unlock()

		if win == nil {
			link.Close()

			return
		}

		view := desktopWindow{window: win, id: nonce}
		// 仲介用WebSocketの寿命とは分けて、登録期限と画面の終了で停止する。
		_ = view.run(context.Background(), panelSession{desktop: desktop, signals: signals, link: link})
	}
	signals.ViewVNC = signals.ViewRDP
	signals.ViewPhysicalSignIn = signals.ViewRDP
}
