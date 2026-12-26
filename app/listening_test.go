//go:build !android

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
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
	first.receive(win, webMessage{text: "sandwich:test:stopListening"})
	first.shutdown()
	next := runtimeState{token: "test", file: file}
	next.useEndpoint(target)
	defer next.shutdown()
	win.calls = nil
	next.receive(win, webMessage{text: "sandwich:test:ready"})

	for _, script := range win.calls {
		if strings.Contains(script, "startListening") {
			t.Fatal("受信停止後の通常起動で受付を再開した")
		}
	}
}

func TestManualResume(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	desktop := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	defer desktop.shutdown()
	desktop.host.Signals.Receiver = nil
	win := &listeningWindow{}
	desktop.receive(win, webMessage{text: "sandwich:test:stopListening"})
	desktop.receive(win, webMessage{text: "sandwich:test:startup"})

	if len(win.calls) != 0 {
		t.Fatalf("停止中の起動: %v", win.calls)
	}

	desktop.receive(win, webMessage{text: "sandwich:test:enableListening"})
	next := runtimeState{file: desktop.file}
	next.useEndpoint(target)
	defer next.shutdown()

	if next.host.Stopped() || len(win.calls) != 1 || win.calls[0] != "window.startListening?.()" {
		t.Fatalf("手動再開: %v", win.calls)
	}
}

func TestInvalidMarker(t *testing.T) {
	desktop := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	if err := os.Mkdir(filepath.Join(filepath.Dir(desktop.file), "receiving-stopped"), privateDir); err != nil {
		t.Fatal(err)
	}

	desktop.useEndpoint(target)
	defer desktop.shutdown()
	win := &listeningWindow{}
	desktop.receive(win, webMessage{text: "sandwich:test:enableListening"})

	if !desktop.host.Stopped() || len(win.calls) != 1 || win.calls[0] != "window.listeningError?.(false)" {
		t.Fatalf("停止設定の異常: %v", win.calls)
	}
}

func TestStopWriteFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "settings")
	desktop := runtimeState{token: "test", file: filepath.Join(dir, "endpoint")}
	desktop.useEndpoint(target)
	defer desktop.shutdown()

	if err := os.WriteFile(dir, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	win := &listeningWindow{}
	desktop.receive(win, webMessage{text: "sandwich:test:stopListening"})

	if len(win.calls) != 1 || win.calls[0] != "window.listeningError?.(true)" {
		t.Fatalf("保存エラー: %v", win.calls)
	}

	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}

	if !desktop.host.Stopped() {
		t.Fatal("保存失敗後に受信が再開された")
	}
}

func TestVerifiedListening(t *testing.T) {
	desktop := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	defer desktop.shutdown()
	win := &listeningWindow{}
	desktop.receive(win, webMessage{text: "sandwich:test:stopListening"})
	desktop.receive(win, webMessage{text: "sandwich:test:verifyListening"})

	if len(win.calls) != 1 || win.calls[0] != `window.startListening?.("verify")` {
		t.Fatalf("本人確認付きの受付を明示できない: %v", win.calls)
	}

	win.calls = nil
	desktop.receive(win, webMessage{text: "sandwich:test:startup"})

	if len(win.calls) != 1 || win.calls[0] != "window.startListening?.()" {
		t.Fatal("通常起動でも本人確認が指定された")
	}
}

func TestResumeWithoutWindow(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	file := filepath.Join(t.TempDir(), "endpoint")
	synctest.Test(t, func(t *testing.T) {
		desktop := runtimeState{token: "test", file: file}
		desktop.useEndpoint(target)
		defer desktop.shutdown()
		checks := 0
		desktop.host.Signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			checks++
			<-ctx.Done()

			return nil, ctx.Err()
		}
		win := &listeningWindow{}
		desktop.receive(win, webMessage{text: "sandwich:test:stopListening"})
		desktop.receive(win, webMessage{text: "sandwich:test:enableListening"})
		desktop.receive(win, webMessage{text: "sandwich:test:enableListening"})
		synctest.Wait()

		if checks != 1 {
			t.Fatalf("画面の応答前に受信登録を確認した回数 %d", checks)
		}
	})
}

func TestVerifySkipsResume(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	file := filepath.Join(t.TempDir(), "endpoint")
	synctest.Test(t, func(t *testing.T) {
		desktop := runtimeState{token: "test", file: file}
		desktop.useEndpoint(target)
		defer desktop.shutdown()
		desktop.host.Signals.Receiver = func(context.Context) (*signaling.Receiver, error) {
			t.Error("本人確認の指定時に端末鍵だけで受信を再開した")

			return nil, nil
		}
		win := &listeningWindow{}
		desktop.receive(win, webMessage{text: "sandwich:test:stopListening"})
		desktop.receive(win, webMessage{text: "sandwich:test:verifyListening"})
		synctest.Wait()
	})
}
