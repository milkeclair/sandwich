//go:build freerdp && cgo

package viewer

import (
	"context"
	"errors"
	"testing"
)

func TestPanelLogin(t *testing.T) {
	panel := NewPanel(panelID)
	prompt := panel.Prompt(func(host, token string) {
		if host != "pc.example" {
			t.Fatal("証明書の名前が一致しません")
		}

		panel.Login(`{"id":"` + panelID + `","token":"` + token + `","user":"test","domain":"desk","password":"fixture"}`)
		panel.Login(`{"id":"` + panelID + `","token":"` + token + `","cancel":true}`)
	})
	account, err := prompt(t.Context(), "pc.example")
	defer clear(account.Password)

	if err != nil || account.User != "test" || account.Domain != "desk" || string(account.Password) != "fixture" {
		t.Fatal("最初の回答が届きません")
	}
}

func TestPanelCancel(t *testing.T) {
	panel := NewPanel(panelID)

	prompt := panel.Prompt(func(_, token string) {
		panel.Login(`{"id":"` + panelID + `","token":"` + token + `","cancel":true}`)
	})
	if _, err := prompt(t.Context(), "pc.example"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPanelStale(t *testing.T) {
	panel := NewPanel(panelID)

	prompt := panel.Prompt(func(_, token string) {
		panel.Login(`{"id":"` + panelID + `","token":"old","user":"test","password":"fixture"}`)
		panel.Login(`{"id":"another","token":"` + token + `","user":"test","password":"fixture"}`)
		panel.Login(`{"id":"` + panelID + `","token":"` + token + `","cancel":true}`)
	})
	if _, err := prompt(t.Context(), "pc.example"); !errors.Is(err, context.Canceled) {
		t.Fatal("別の要求の回答が届きました")
	}
}

func TestPanelInterrupted(t *testing.T) {
	panel := NewPanel(panelID)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var password []byte

	prompt := panel.Prompt(func(_, token string) {
		panel.Login(`{"id":"` + panelID + `","token":"` + token + `","user":"test","password":"fixture"}`)
		password = panel.login.account.Password
		cancel()
	})
	if _, err := prompt(ctx, "pc.example"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if len(password) == 0 || string(password) != "\x00\x00\x00\x00\x00\x00\x00" {
		t.Fatal("中断した入力が残っています")
	}
}

func TestPanelAfterClose(t *testing.T) {
	panel := NewPanel(panelID)
	panel.Close()

	prompt := panel.Prompt(func(string, string) { t.Fatal("切断済みの画面に表示しました") })
	if _, err := prompt(t.Context(), "pc.example"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPanelLoginClose(t *testing.T) {
	panel := NewPanel(panelID)

	prompt := panel.Prompt(func(string, string) { panel.Close() })
	if _, err := prompt(t.Context(), "pc.example"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
