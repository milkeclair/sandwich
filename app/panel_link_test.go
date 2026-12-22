//go:build freerdp && cgo && !android

package main

import (
	"context"
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

func TestPanelUnverified(t *testing.T) {
	state, _ := openedPanel(t)
	state.closePanel()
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
		Purpose: authentication.RDP, Origin: target, Local: view.id, Remote: strings.Repeat("b", 36),
		Self: pairing.FromKey(local), Target: device,
		Allowed: func(context.Context, pairing.Device) (bool, error) { return true, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	prompt := func(context.Context, string) (rdp.Account, error) {
		t.Error("照合前に認証画面が開きました")
		return rdp.Account{}, rdp.ErrLogin
	}
	err = view.run(t.Context(), state, state.host.Signals, link, "pc.example", prompt)
	if !errors.Is(err, pairing.ErrKey) || state.panel != nil {
		t.Fatal("照合のない接続を終了できません", err)
	}
}
