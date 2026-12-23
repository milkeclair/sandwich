//go:build !android

package main

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

type restartCase struct {
	resume  string
	stopped bool
}

func updateReceiver(t *testing.T, setup restartCase) (bool, []string) {
	t.Helper()
	t.Setenv("SANDWICH_RESTART", "1")
	t.Setenv("SANDWICH_RESUME", setup.resume)
	t.Setenv("SANDWICH_STAGE", "")
	desktop := runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	defer desktop.shutdown()

	if setup.stopped {
		if err := desktop.host.SetPaused(true); err != nil {
			t.Fatal(err)
		}
	}

	win := &listeningWindow{}
	checked := false
	synctest.Test(t, func(_ *testing.T) {
		desktop.host.Signals.Receiver = func(context.Context) (*signaling.Receiver, error) {
			checked = true

			return nil, nil
		}
		desktop.host.Listen()
		desktop.receive(win, webMessage{text: "sandwich:test:ready"})
		synctest.Wait()
	})

	return checked, win.calls
}

func TestUpdateResume(t *testing.T) {
	if checked, _ := updateReceiver(t, restartCase{resume: "1", stopped: false}); !checked {
		t.Fatal("更新成功を通知した後も受信登録の確認が始まらない")
	}
}

func TestUpdateStopped(t *testing.T) {
	if checked, _ := updateReceiver(t, restartCase{resume: "1", stopped: true}); checked {
		t.Fatal("受信停止中に更新後の受付を再開した")
	}
}

func TestUpdateIdle(t *testing.T) {
	if checked, _ := updateReceiver(t, restartCase{resume: "0", stopped: false}); checked {
		t.Fatal("更新前に待ち受けていなかった端末で受付を開始した")
	}
}

func TestUpdateWindow(t *testing.T) {
	_, calls := updateReceiver(t, restartCase{resume: "1", stopped: false})
	if !slices.Equal(calls, []string{"window.scheduleUpdate?.(true)", "window.startListening?.()"}) &&
		!slices.Equal(calls, []string{"window.startListening?.()"}) {
		t.Fatal("画面に受付の引き継ぎを1回だけ通知する必要がある", calls)
	}
}
