//go:build !android

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestLogoutRestart(t *testing.T) {
	desktop := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	desktop.host.Signals = signaling.New(target)
	defer desktop.shutdown()
	win := &listeningWindow{}
	desktop.receive(win, webMessage{text: "sandwich:test:logout"})
	next := runtimeState{token: "test", file: desktop.file}
	next.useEndpoint(target)
	defer next.shutdown()
	win.calls = nil
	next.receive(win, webMessage{text: "sandwich:test:startup"})

	if len(win.calls) != 0 {
		t.Fatal("ログアウト後の再起動で受付が再開された")
	}
}

func TestLogoutResume(t *testing.T) {
	desktop := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	desktop.host.Signals = signaling.New(target)
	defer desktop.shutdown()
	win := &listeningWindow{}
	desktop.receive(win, webMessage{text: "sandwich:test:logout"})
	win.calls = nil
	desktop.receive(win, webMessage{text: "sandwich:test:enableListening"})

	if len(win.calls) != 1 || win.calls[0] != "window.startListening?.()" {
		t.Fatal("手動で受付を再開できない")
	}
}

func TestLogoutWriteFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(dir, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	desktop := runtimeState{token: "test", file: filepath.Join(dir, "endpoint")}
	desktop.useEndpoint(target)
	desktop.host.Signals = signaling.New(target)
	defer desktop.shutdown()
	win := &listeningWindow{}
	desktop.receive(win, webMessage{text: "sandwich:test:logout"})

	if len(win.calls) != 1 || win.calls[0] != "window.logoutReply?.(true,false)" {
		t.Fatal("受信停止を保存できないことが画面に伝わらない")
	}
}
