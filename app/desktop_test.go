//go:build !android

package main

import (
	"context"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func checksReceiver(t *testing.T, state *runtimeState) bool {
	t.Helper()
	called := false
	synctest.Test(t, func(_ *testing.T) {
		state.signals = signaling.New(target)
		defer state.signals.Close()
		state.signals.Receiver = func(context.Context) (*signaling.Receiver, error) {
			called = true
			return nil, nil
		}
		state.prepareListening()
		synctest.Wait()
	})
	return called
}

func TestDesktopListening(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	state := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	if !checksReceiver(t, &state) {
		t.Fatal("画面の起動前に受信登録を確認していない")
	}
}

func TestUpdateListening(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "1")
	t.Setenv("SANDWICH_RESUME", "1")
	state := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	if checksReceiver(t, &state) {
		t.Fatal("更新版の起動成功を確認する前に受付を開始した")
	}
}

func TestDesktopStopped(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	file := filepath.Join(t.TempDir(), "endpoint")
	previous := runtimeState{file: file, signals: signaling.New(target)}
	if err := previous.setPaused(true); err != nil {
		t.Fatal(err)
	}
	state := runtimeState{file: file}
	if checksReceiver(t, &state) {
		t.Fatal("受信停止中に端末鍵を開いた")
	}
}

func TestTrayStopBeforeWindow(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	state := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	state.tray.display = func(string) {}
	synctest.Test(t, func(t *testing.T) {
		state.signals = signaling.New(target)
		defer state.signals.Close()
		state.signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		state.prepareListening()
		synctest.Wait()
		state.stopTray(&listeningWindow{})
		synctest.Wait()
		next := runtimeState{file: state.file}
		if !next.stopped() {
			t.Fatal("起動直後にトレイで停止した受付が次回起動時に復活する")
		}
	})
}

func TestPausedTray(t *testing.T) {
	state := runtimeState{paused: true}
	state.tray.display = func(string) { t.Fatal("停止済みの受付が再表示された") }
	state.trayMessage(&listeningWindow{}, "listening")
}

func TestMissingReceiverTray(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	state := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	state.tray.display = func(string) {}
	checksReceiver(t, &state)
	if _, mode := state.tray.current(); mode != "idle" {
		t.Fatal("受信未登録の確認後も接続中の表示が残った", mode)
	}
}

func TestTrayStopAfterSharing(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	state := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	state.tray.display = func(string) {}
	synctest.Test(t, func(t *testing.T) {
		state.signals = signaling.New(target)
		defer state.signals.Close()
		state.signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		state.prepareListening()
		synctest.Wait()
		state.tray.share("first")
		state.tray.share("")
		state.signals.StartupStatus("listening")
		state.stopTray(&listeningWindow{})
		synctest.Wait()
		next := runtimeState{file: state.file}
		if !next.stopped() {
			t.Fatal("共有終了後に再開した受付をトレイから停止できない")
		}
	})
}

func TestTrayEarlyResume(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	state := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	state.tray.display = func(string) {}
	checksReceiver(t, &state)
	state.tray.share("previous")
	state.signals.StartupStatus("starting")
	state.signals.StartupStatus("listening")
	state.tray.share("")
	if _, mode := state.tray.current(); mode != "listening" {
		t.Fatal("前の共有の後片付けで次の受付が消えた", mode)
	}
}

func TestStartupWithoutTray(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	state := runtimeState{file: filepath.Join(t.TempDir(), "endpoint")}
	synctest.Test(t, func(t *testing.T) {
		state.signals = signaling.New(target)
		defer state.signals.Close()
		state.signals.Receiver = func(ctx context.Context) (*signaling.Receiver, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		state.prepareListening()
		synctest.Wait()
		if _, mode := state.tray.current(); mode != "starting" {
			t.Fatalf("トレイの生成前に受付状態を保持できません %q", mode)
		}
	})
}
