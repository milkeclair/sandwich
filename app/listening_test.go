//go:build !android

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type listeningWindow struct {
	application.Window
	calls []string
}

func (w *listeningWindow) ExecJS(script string) { w.calls = append(w.calls, script) }

func TestStoppedRestart(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	file := filepath.Join(t.TempDir(), "endpoint")
	first := runtimeState{token: "test", file: file}
	first.useEndpoint(target)
	win := &listeningWindow{}
	first.receive(win, "sandwich:test:stopListening", nil)
	first.shutdown()
	next := runtimeState{token: "test", file: file}
	next.useEndpoint(target)
	defer next.shutdown()
	win.calls = nil
	next.receive(win, "sandwich:test:ready", nil)
	for _, script := range win.calls {
		if strings.Contains(script, "startListening") {
			t.Fatal("受信停止後の通常起動で受付を再開した")
		}
	}
}

func TestManualResume(t *testing.T) {
	state := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	state.useEndpoint(target)
	defer state.shutdown()
	win := &listeningWindow{}
	state.receive(win, "sandwich:test:stopListening", nil)
	state.receive(win, "sandwich:test:startup", nil)
	if len(win.calls) != 0 {
		t.Fatalf("停止中の起動: %v", win.calls)
	}
	state.receive(win, "sandwich:test:enableListening", nil)
	next := runtimeState{file: state.file}
	if next.stopped() || len(win.calls) != 1 || win.calls[0] != "window.startListening?.()" {
		t.Fatalf("手動再開: %v", win.calls)
	}
}

func TestInvalidMarker(t *testing.T) {
	state := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	if err := os.Mkdir(state.stopFile(), privateDir); err != nil {
		t.Fatal(err)
	}
	state.useEndpoint(target)
	defer state.shutdown()
	win := &listeningWindow{}
	state.receive(win, "sandwich:test:enableListening", nil)
	if !state.stopped() || len(win.calls) != 1 || win.calls[0] != "window.listeningError?.(false)" {
		t.Fatalf("停止設定の異常: %v", win.calls)
	}
}

func TestStopWriteFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "settings")
	state := runtimeState{token: "test", file: filepath.Join(dir, "endpoint")}
	state.useEndpoint(target)
	defer state.shutdown()
	if err := os.WriteFile(dir, nil, privateFile); err != nil {
		t.Fatal(err)
	}
	win := &listeningWindow{}
	state.receive(win, "sandwich:test:stopListening", nil)
	if len(win.calls) != 1 || win.calls[0] != "window.listeningError?.(true)" {
		t.Fatalf("保存エラー: %v", win.calls)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if !state.stopped() {
		t.Fatal("保存失敗後に受信が再開された")
	}
}

func TestVerifiedListening(t *testing.T) {
	state := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	state.useEndpoint(target)
	defer state.shutdown()
	win := &listeningWindow{}
	state.receive(win, "sandwich:test:stopListening", nil)
	state.receive(win, "sandwich:test:verifyListening", nil)
	if len(win.calls) != 1 || win.calls[0] != "window.startListening?.(true)" {
		t.Fatalf("本人確認付きの受付を明示できない: %v", win.calls)
	}
	win.calls = nil
	state.receive(win, "sandwich:test:startup", nil)
	if len(win.calls) != 1 || win.calls[0] != "window.startListening?.()" {
		t.Fatal("通常起動でも本人確認が指定された")
	}
}
