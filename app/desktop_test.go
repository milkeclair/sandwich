//go:build !android

package main

import (
	"context"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func checksReceiver(t *testing.T, desktop *runtimeState) bool {
	t.Helper()
	called := false
	synctest.Test(t, func(_ *testing.T) {
		desktop.useEndpoint(target)
		defer desktop.host.Close()
		desktop.host.Signals.Receiver = func(context.Context) (*signaling.Receiver, error) {
			called = true

			return nil, nil
		}
		desktop.host.Listen()
		synctest.Wait()
	})

	return called
}

func TestDesktopListening(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")

	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	if !checksReceiver(t, &desktop) {
		t.Fatal("画面の起動前に受信登録を確認していない")
	}
}

func TestUpdateListening(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "1")
	t.Setenv("SANDWICH_RESUME", "1")

	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	if checksReceiver(t, &desktop) {
		t.Fatal("更新版の起動成功を確認する前に受付を開始した")
	}
}

func TestDesktopStopped(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	file := filepath.Join(t.TempDir(), "endpoint")
	previous := runtimeState{file: file}
	previous.useEndpoint(target)
	defer previous.shutdown()

	if err := previous.host.SetPaused(true); err != nil {
		t.Fatal(err)
	}

	desktop := runtimeState{file: file}
	if checksReceiver(t, &desktop) {
		t.Fatal("受信停止中に端末鍵を開いた")
	}
}

func TestTrayStopBeforeWindow(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.tray.display = func(string) {}
	synctest.Test(t, func(t *testing.T) {
		desktop.useEndpoint(target)
		defer desktop.host.Close()
		desktop.host.Signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		}
		desktop.host.Listen()
		synctest.Wait()
		desktop.stopTray(&listeningWindow{})
		synctest.Wait()
		next := runtimeState{file: desktop.file}
		next.useEndpoint(target)
		defer next.shutdown()

		if !next.host.Stopped() {
			t.Fatal("起動直後にトレイで停止した受付が次回起動時に復活する")
		}
	})
}

func TestPausedTray(t *testing.T) {
	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.useEndpoint(target)
	defer desktop.shutdown()

	if err := desktop.host.SetPaused(true); err != nil {
		t.Fatal(err)
	}

	desktop.tray.display = func(string) { t.Fatal("停止済みの受付が再表示された") }
	desktop.trayMessage(&listeningWindow{}, "listening")
}

func TestMissingReceiverTray(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.tray.display = func(string) {}
	checksReceiver(t, &desktop)

	if _, mode := desktop.tray.current(); mode != "idle" {
		t.Fatal("受信未登録の確認後も接続中の表示が残った", mode)
	}
}

func TestTrayStopAfterSharing(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.tray.display = func(string) {}
	synctest.Test(t, func(t *testing.T) {
		desktop.useEndpoint(target)
		defer desktop.host.Close()
		desktop.host.Signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		}
		desktop.host.Listen()
		synctest.Wait()
		desktop.tray.share("first")
		desktop.tray.share("")
		desktop.host.Signals.StartupStatus("listening")
		desktop.stopTray(&listeningWindow{})
		synctest.Wait()
		next := runtimeState{file: desktop.file}
		next.useEndpoint(target)
		defer next.shutdown()

		if !next.host.Stopped() {
			t.Fatal("共有終了後に再開した受付をトレイから停止できない")
		}
	})
}

func TestTrayEarlyResume(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	desktop.tray.display = func(string) {}
	desktop.useEndpoint(target)
	defer desktop.shutdown()
	desktop.tray.share("previous")
	desktop.host.Signals.StartupStatus("starting")
	desktop.host.Signals.StartupStatus("listening")
	desktop.tray.share("")

	if _, mode := desktop.tray.current(); mode != "listening" {
		t.Fatal("前の共有の後片付けで次の受付が消えた", mode)
	}
}

func TestStartupWithoutTray(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	desktop := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	synctest.Test(t, func(t *testing.T) {
		desktop.useEndpoint(target)
		defer desktop.host.Close()
		desktop.host.Signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		}
		desktop.host.Listen()
		synctest.Wait()

		if _, mode := desktop.tray.current(); mode != "starting" {
			t.Fatalf("トレイの生成前に受付状態を保持できません %q", mode)
		}
	})
}
