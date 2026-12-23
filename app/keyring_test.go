//go:build !android

package main

import (
	"context"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type lookupWindow struct {
	application.Window
	started chan struct{}
}

func (w *lookupWindow) ExecJS(script string) {
	if script == "window.startListening?.()" {
		w.started <- struct{}{}
	}
}

func delayedKeyring(t *testing.T) (*runtimeState, *lookupWindow) {
	t.Helper()
	desktop := &runtimeState{token: "test", file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	t.Cleanup(desktop.shutdown)
	ready := time.Now().Add(time.Second)
	desktop.host.Signals.Receiver = func(context.Context) (*signaling.Receiver, error) {
		if time.Now().Before(ready) {
			return nil, keystore.ErrUnavailable
		}

		return nil, nil
	}
	desktop.host.Listen()
	synctest.Wait()
	win := &lookupWindow{started: make(chan struct{}, 2)}
	desktop.receive(win, webMessage{text: "sandwich:test:ready"})

	return desktop, win
}

func TestDelayedKeyring(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	synctest.Test(t, func(t *testing.T) {
		_, win := delayedKeyring(t)
		if len(win.started) != 0 {
			t.Fatal("鍵保管の起動前に画面から端末を読み出そうとした")
		}

		time.Sleep(time.Second)
		synctest.Wait()

		if len(win.started) != 1 {
			t.Fatal("鍵保管の起動後に受付を画面に引き継げない")
		}
	})
}

func TestStopDuringKeyring(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	synctest.Test(t, func(t *testing.T) {
		desktop, win := delayedKeyring(t)
		desktop.receive(win, webMessage{text: "sandwich:test:stopListening"})
		time.Sleep(time.Minute)
		synctest.Wait()

		if len(win.started) != 0 {
			t.Fatal("停止後に古い起動要求を画面へ渡した")
		}
	})
}
