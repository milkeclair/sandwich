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

func (probe *panelProbe) Handle(raw string) { probe.message = raw }
func (probe *panelProbe) Close()            { probe.stopped = true }

func openedPanel(t *testing.T) (*runtimeState, *panelProbe) {
	t.Helper()
	state := &runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	state.useEndpoint(target)
	t.Cleanup(state.shutdown)
	probe := &panelProbe{}
	state.panel = probe
	return state, probe
}

func TestPanelControl(t *testing.T) {
	state, probe := openedPanel(t)
	state.receive(&listeningWindow{}, "sandwich:test:desktop:"+`{"kind":"next"}`, nil)
	if probe.message != `{"kind":"next"}` {
		t.Fatal(probe.message)
	}
}

func TestPanelOrigin(t *testing.T) {
	state, probe := openedPanel(t)
	state.receive(&listeningWindow{}, "sandwich:wrong:desktop:"+`{"kind":"stop"}`, nil)
	if probe.message != "" {
		t.Fatal("送信元の確認に失敗した操作が届きました")
	}
}

func TestPanelEndpoint(t *testing.T) {
	state, probe := openedPanel(t)
	state.useEndpoint("https://other.example/")
	if !probe.stopped {
		t.Fatal("以前の接続先に操作を送れる状態です")
	}
}

func TestPanelLogout(t *testing.T) {
	state, probe := openedPanel(t)
	state.host.Signals = signaling.New(target)
	state.receive(&listeningWindow{}, "sandwich:test:logout", nil)
	if !probe.stopped {
		t.Fatal("ログアウト後も復旧画面が残っています")
	}
}
