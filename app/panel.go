//go:build freerdp && cgo

package main

import (
	"context"
	"encoding/json"

	"github.com/milkeclair/sandwich/app/internal/application/role/viewer"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type desktopWindow struct {
	window application.Window
	id     string
}

func (w desktopWindow) send(kind string, picture *viewer.Picture) {
	data, err := json.Marshal(struct {
		ID      string          `json:"id"`
		Kind    string          `json:"kind"`
		Picture *viewer.Picture `json:"picture,omitempty"`
	}{w.id, kind, picture})
	if err == nil {
		w.window.ExecJS("window.desktopReply?.(" + string(data) + ")")
	}
}

// run はGoが照合した復旧接続を引き取る。画面からは接続先や通信方式を指定できない。
func (w desktopWindow) run(ctx context.Context, state *runtimeState, signals *signaling.Client, link *peer.Link, host string, prompt rdp.Prompt) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if signals == nil || ctx.Err() != nil || !signals.WatchViewer(w.id, cancel) {
		link.Close()
		return rdp.ErrStream
	}
	return w.display(ctx, state, signals, link, host, prompt)
}

func (w desktopWindow) display(ctx context.Context, state *runtimeState, signals *signaling.Client, link *peer.Link, host string, prompt rdp.Prompt) error {
	state.lock.Lock()
	if signals == nil || state.host.Signals != signals || state.panel != nil || ctx.Err() != nil {
		state.lock.Unlock()
		link.Close()
		return rdp.ErrStream
	}
	panel := viewer.NewPanel(w.id)
	state.panel = panel
	state.lock.Unlock()

	w.send("start", nil)
	err := panel.Run(ctx, link, host, prompt, func(pic viewer.Picture) {
		w.send("picture", &pic)
	})
	state.lock.Lock()
	if state.panel == panel {
		state.closePanel()
	}
	state.lock.Unlock()
	w.send("end", nil)
	return err
}
