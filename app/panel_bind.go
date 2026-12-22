//go:build freerdp && cgo

package main

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func (state *runtimeState) bindDesktop() {
	signals := state.host.Signals
	signals.ViewRDP = func(nonce string, link *peer.Link) {
		state.lock.Lock()
		win := state.window
		state.lock.Unlock()
		if win == nil {
			link.Close()
			return
		}
		view := desktopWindow{window: win, id: nonce}
		// 仲介用WebSocketの寿命とは分けて、登録期限と画面の終了で停止する。
		_ = view.run(context.Background(), state, signals, link)
	}
	signals.ViewVNC = signals.ViewRDP
}
