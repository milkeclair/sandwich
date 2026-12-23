//go:build freerdp && cgo && !android

package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/application/role/viewer"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

func panelLink(t *testing.T, purpose authentication.Purpose) (desktopWindow, *peer.Link) {
	t.Helper()
	local, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	remote, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	device := pairing.FromKey(remote)
	device.Binding = strings.Repeat("c", 64)
	win := &listeningWindow{}
	view := desktopWindow{window: win, id: strings.Repeat("a", 36)}
	link, err := peer.NewLink(t.Context(), peer.Recovery{
		Purpose: purpose, Origin: target, Local: view.id, Remote: strings.Repeat("b", 36),
		Self: pairing.FromKey(local), Target: device,
		Allowed: func(context.Context, pairing.Device) (bool, error) { return true, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return view, link
}

func TestPanelMissingLease(t *testing.T) {
	desktop, _ := openedPanel(t)
	desktop.closePanel()
	view, link := panelLink(t, authentication.RDP)
	win := &listeningWindow{}
	view.window = win
	err := view.run(t.Context(), panelSession{desktop: desktop, signals: desktop.host.Signals, link: link})
	if !errors.Is(err, rdp.ErrStream) || len(win.calls) != 0 {
		t.Fatal("期限のない接続で画面を開始しました", err)
	}
}

func TestPanelUnverified(t *testing.T) {
	desktop, _ := openedPanel(t)
	desktop.closePanel()
	view, link := panelLink(t, authentication.RDP)
	win := &listeningWindow{}
	view.window = win
	err := view.display(t.Context(), panelSession{desktop: desktop, signals: desktop.host.Signals, link: link})
	for _, call := range win.calls {
		if strings.Contains(call, `"login"`) {
			t.Fatal("照合前に認証画面が開きました")
		}
	}
	if !errors.Is(err, pairing.ErrKey) || desktop.panel != nil {
		t.Fatal("照合のない接続を終了できません", err)
	}
}

func TestPanelBinding(t *testing.T) {
	desktop, _ := openedPanel(t)
	desktop.closePanel()
	win := &listeningWindow{}
	desktop.window = win
	view, link := panelLink(t, authentication.RDP)
	if desktop.host.Signals.ViewRDP == nil {
		t.Fatal("復旧画面が未設定です")
	}
	desktop.host.Signals.ViewRDP(view.id, link)
	if len(win.calls) > 0 {
		t.Fatal("登録期限のない要求で画面が開きました")
	}
}

func TestPanelLoginReply(t *testing.T) {
	desktop, _ := openedPanel(t)
	desktop.closePanel()
	win := &listeningWindow{}
	desktop.window = win
	id := strings.Repeat("a", 36)
	panel := viewer.NewPanel(id)
	desktop.panel = panel
	prompt := panel.Prompt(func(_, token string) {
		raw := "sandwich:test:desktop:login:" + `{"id":"` + id + `","token":"` + token + `","user":"test","password":"fixture"}`
		desktop.receive(win, webMessage{text: raw})
	})
	account, err := prompt(t.Context(), "pc.example")
	defer clear(account.Password)
	if err != nil || string(account.Password) != "fixture" || len(win.calls) != 0 {
		t.Fatal("認証の回答をローカルで処理できません", err)
	}
}

func TestVNCUnverified(t *testing.T) {
	desktop, _ := openedPanel(t)
	desktop.closePanel()
	view, link := panelLink(t, authentication.VNC)
	win := &listeningWindow{}
	view.window = win
	err := view.display(t.Context(), panelSession{desktop: desktop, signals: desktop.host.Signals, link: link})
	if !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
	for _, call := range win.calls {
		if strings.Contains(call, `"login"`) {
			t.Fatal("照合前に認証画面が開きました")
		}
	}
}

func TestVNCBinding(t *testing.T) {
	desktop, _ := openedPanel(t)
	desktop.closePanel()
	win := &listeningWindow{}
	desktop.window = win
	view, link := panelLink(t, authentication.VNC)
	if desktop.host.Signals.ViewVNC == nil {
		t.Fatal("WayVNCの復旧画面が未設定です")
	}
	desktop.host.Signals.ViewVNC(view.id, link)
	if len(win.calls) > 0 {
		t.Fatal("登録期限のない要求で画面が開きました")
	}
}

func TestPanelLoginFields(t *testing.T) {
	win := &listeningWindow{}
	view := desktopWindow{window: win, id: "connection"}
	view.send(desktopEvent{Kind: "login", panelLogin: panelLogin{Host: "example.org", Token: "challenge"}})

	if len(win.calls) != 1 {
		t.Fatalf("通知回数 = %d", len(win.calls))
	}

	body := strings.TrimSuffix(strings.TrimPrefix(win.calls[0], "window.desktopReply?.("), ")")
	var fields map[string]string
	if err := json.Unmarshal([]byte(body), &fields); err != nil {
		t.Fatal(err)
	}

	if !maps.Equal(fields, map[string]string{"id": "connection", "kind": "login", "host": "example.org", "token": "challenge"}) {
		t.Fatalf("ログイン確認の通知 = %v", fields)
	}
}
