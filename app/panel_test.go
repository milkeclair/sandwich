//go:build !android

package main

import (
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

type panelProbe struct {
	message string
	stopped bool
}

func (probe *panelProbe) Login(raw string) { probe.message = raw }

func (probe *panelProbe) Handle(raw string) { probe.message = raw }

func (probe *panelProbe) Close() { probe.stopped = true }

func openedPanel(t *testing.T) (*runtimeState, *panelProbe) {
	t.Helper()
	desktop := &runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	t.Cleanup(desktop.shutdown)
	probe := &panelProbe{}
	desktop.panel = probe

	return desktop, probe
}

func TestPanelControl(t *testing.T) {
	desktop, probe := openedPanel(t)
	desktop.window = &listeningWindow{}
	desktop.receive(desktop.window, webMessage{text: "sandwich:test:desktop:" + `{"kind":"next"}`})

	if probe.message != `{"kind":"next"}` {
		t.Fatal(probe.message)
	}
}

func TestPanelOrigin(t *testing.T) {
	desktop, probe := openedPanel(t)
	desktop.window = &listeningWindow{}
	desktop.receive(desktop.window, webMessage{text: "sandwich:wrong:desktop:" + `{"kind":"stop"}`})

	if probe.message != "" {
		t.Fatal("送信元の確認に失敗した操作が届きました")
	}
}

func TestPanelEndpoint(t *testing.T) {
	desktop, probe := openedPanel(t)
	desktop.useEndpoint("https://other.example/")

	if !probe.stopped {
		t.Fatal("以前の接続先に操作を送れる状態です")
	}
}

func TestPanelLogout(t *testing.T) {
	desktop, probe := openedPanel(t)
	desktop.host.Signals = signaling.New(target)
	desktop.receive(&listeningWindow{}, webMessage{text: "sandwich:test:logout"})

	if !probe.stopped {
		t.Fatal("ログアウト後も復旧画面が残っています")
	}
}

func TestPanelForeignWindow(t *testing.T) {
	desktop, probe := openedPanel(t)
	desktop.window = &listeningWindow{}
	desktop.receive(&listeningWindow{}, webMessage{text: "sandwich:test:desktop:login:fixture"})

	if probe.message != "" {
		t.Fatal("別のウィンドウから回答できました")
	}
}

func TestPanelCurrentWindow(t *testing.T) {
	desktop, probe := openedPanel(t)
	desktop.window = &listeningWindow{}
	desktop.receive(desktop.window, webMessage{text: "sandwich:test:desktop:login:fixture"})

	if probe.message != "fixture" {
		t.Fatal("操作中のウィンドウから回答できません")
	}
}
