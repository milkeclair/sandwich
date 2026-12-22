//go:build freerdp && cgo

package main

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/milkeclair/sandwich/app/internal/application/role/viewer"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/transport/vnc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type desktopWindow struct {
	window application.Window
	id     string
}

type desktopEvent struct {
	Protocol authentication.Purpose `json:"protocol,omitempty"`
	ID       string                 `json:"id"`
	Kind     string                 `json:"kind"`
	Picture  *viewer.Picture        `json:"picture,omitempty"`
	Host     string                 `json:"host,omitempty"`
	Token    string                 `json:"token,omitempty"`
	Reason   string                 `json:"reason,omitempty"`
}

func (w desktopWindow) send(event desktopEvent) {
	event.ID = w.id
	data, err := json.Marshal(event)
	if err == nil {
		w.window.ExecJS("window.desktopReply?.(" + string(data) + ")")
	}
}

// run はGoが照合した復旧接続を引き取る。画面からは接続先や通信方式を指定できない。
func (w desktopWindow) run(ctx context.Context, state *runtimeState, signals *signaling.Client, link *peer.Link) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if signals == nil || ctx.Err() != nil || !signals.WatchViewer(w.id, cancel) {
		link.Close()
		return rdp.ErrStream
	}
	return w.display(ctx, state, signals, link)
}

func (w desktopWindow) display(ctx context.Context, state *runtimeState, signals *signaling.Client, link *peer.Link) error {
	state.lock.Lock()
	if signals == nil || state.host.Signals != signals || state.panel != nil || ctx.Err() != nil {
		state.lock.Unlock()
		link.Close()
		return rdp.ErrStream
	}
	panel := viewer.NewPanel(w.id)
	state.panel = panel
	state.lock.Unlock()

	w.send(desktopEvent{Kind: "start", Protocol: link.Purpose()})
	prompt := panel.Prompt(func(host, token string) {
		w.send(desktopEvent{Kind: "login", Host: host, Token: token})
	})
	err := panel.Run(ctx, link, prompt, func(pic viewer.Picture) {
		w.send(desktopEvent{Kind: "picture", Picture: &pic})
	})
	end := desktopEvent{Kind: "end"}
	state.lock.Lock()
	if state.panel == panel {
		if state.host.Signals == signals && panel.CanResume(err) && state.host.Devices.ResumeDesktop(ctx, link, w.id) {
			end.Reason = "handoff"
		}
		state.closePanel()
	}
	state.lock.Unlock()
	switch {
	case errors.Is(err, rdp.ErrCertificate), errors.Is(err, vnc.ErrCertificate), errors.Is(err, peer.ErrName):
		end.Reason = "certificate"
	case errors.Is(err, rdp.ErrLogin), errors.Is(err, vnc.ErrLogin):
		end.Reason = "login"
	}
	w.send(end)
	return err
}
