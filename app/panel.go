//go:build freerdp && cgo

package main

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"sync"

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
	Kind     string                 `json:"kind"`
	Picture  *viewer.Picture        `json:"picture,omitempty"`
	Reason   string                 `json:"reason,omitempty"`
	panelLogin
}

type panelLogin struct {
	Host  string `json:"host,omitempty"`
	Token string `json:"token,omitempty"`
}

func (w desktopWindow) send(event desktopEvent) {
	payload, err := json.Marshal(struct {
		ID string `json:"id"`
		desktopEvent
	}{ID: w.id, desktopEvent: event})
	if err == nil {
		w.window.ExecJS("window.desktopReply?.(" + string(payload) + ")")
	}
}

type panelSession struct {
	desktop *runtimeState
	signals *signaling.Client
	link    *peer.Link
}

// run はGoが照合した復旧接続を引き取る。画面からは接続先や通信方式を指定できない。
func (w desktopWindow) run(ctx context.Context, session panelSession) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	if session.signals == nil || ctx.Err() != nil || !session.signals.WatchViewer(w.id, cancel) {
		session.link.Close()

		return rdp.ErrStream
	}

	return w.display(ctx, session)
}

func (w desktopWindow) display(ctx context.Context, session panelSession) error {
	desktop, signals, link := session.desktop, session.signals, session.link

	panel := session.attach(ctx, w.id)
	if panel == nil {
		link.Close()

		return rdp.ErrStream
	}

	err := w.show(ctx, panel, session)
	end := desktopEvent{Kind: "end"}
	desktop.lock.Lock()
	if desktop.panel == panel {
		if desktop.host.Signals == signals && panel.CanResume(err) && desktop.host.Devices.ResumeDesktop(ctx, link, w.id) {
			end.Reason = "handoff"
		}

		desktop.closePanel()
	}

	desktop.lock.Unlock()

	end.classify(err)

	session.finishRecovery(w, end)

	return err
}

func (w desktopWindow) show(ctx context.Context, panel *viewer.Panel, session panelSession) error {
	link := session.link
	w.send(desktopEvent{Kind: "start", Protocol: link.Purpose()})
	prompt := panel.Prompt(func(host, token string) {
		w.send(desktopEvent{Kind: "login", Host: host, Token: token})
	})

	var prepare sync.Once

	return panel.Run(ctx, link, viewer.PanelView{Prompt: prompt, Draw: func(pic viewer.Picture) {
		prepare.Do(func() {
			if target, ok := link.RDPTarget(w.id); ok {
				session.desktop.beginHandoffViewer(handoffTarget{local: w.id, device: target, source: authentication.RDP})
			} else if target, ok := link.VNCTarget(w.id); ok {
				session.desktop.beginHandoffViewer(handoffTarget{local: w.id, device: target, source: authentication.VNC})
			}
		})
		w.send(desktopEvent{Kind: "picture", Picture: &pic})
	}})
}

func (session panelSession) attach(ctx context.Context, nonce string) *viewer.Panel {
	desktop := session.desktop
	desktop.lock.Lock()
	defer desktop.lock.Unlock()

	if session.signals == nil || desktop.host.Signals != session.signals || desktop.panel != nil || ctx.Err() != nil {
		return nil
	}

	panel := viewer.NewPanel(nonce)
	desktop.panel = panel

	return panel
}

func (end *desktopEvent) classify(err error) {
	switch {
	case errors.Is(err, rdp.ErrHostname):
		end.Reason = "certificate_name"
	case errors.Is(err, rdp.ErrIssuer):
		end.Reason = "certificate_issuer"
	case errors.Is(err, rdp.ErrValidity):
		end.Reason = "certificate_validity"
	case errors.Is(err, rdp.ErrCertificate), errors.Is(err, vnc.ErrCertificate), errors.Is(err, peer.ErrName):
		end.Reason = "certificate"
	case errors.Is(err, rdp.ErrLogin), errors.Is(err, vnc.ErrLogin):
		end.Reason = "login"
	}
}

func (desktop *runtimeState) isHandoffCancelled(input webMessage) bool {
	if !allowed(input, sender{platform: runtime.GOOS, token: desktop.token}) {
		return false
	}

	raw, ok := strings.CutPrefix(input.text, "sandwich:"+desktop.token+":signal:")
	if !ok {
		return false
	}

	var command struct{ Action string }

	return json.Unmarshal([]byte(raw), &command) == nil && command.Action == "close"
}
