package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (state *runtimeState) prepareListening() {
	// 更新後は画面が起動を通知してから、更新前の受付状態に戻す。
	if runtime.GOOS == "android" || os.Getenv("SANDWICH_RESTART") == "1" || state.stopped() || state.session.Busy() {
		return
	}
	if state.signals.StartupStatus == nil {
		state.signals.StartupStatus = state.tray.startup
	}
	state.signals.Listen()
}

func (state *runtimeState) stopFile() string {
	return filepath.Join(filepath.Dir(state.file), "receiving-stopped")
}

func (state *runtimeState) stopped() bool {
	if state.paused {
		return true
	}
	_, err := os.Lstat(state.stopFile())
	return !errors.Is(err, os.ErrNotExist)
}

func (state *runtimeState) setPaused(paused bool) error {
	file := state.stopFile()
	if !paused {
		info, err := os.Lstat(file)
		if err == nil {
			if !info.Mode().IsRegular() {
				return os.ErrInvalid
			}
			err = os.Remove(file)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		state.paused = false
		state.signals.SetPaused(false)
		return nil
	}
	// 設定を書き込めない場合も、起動中の受付と再試行はここで止める。
	state.paused = true
	state.signals.SetPaused(true)
	state.session.Interrupt()
	if err := os.MkdirAll(filepath.Dir(file), privateDir); err != nil {
		return err
	}
	marker, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, privateFile)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return marker.Close()
}

func (state *runtimeState) listeningMessage(msg string, win application.Window) bool {
	switch msg {
	case "sandwich:startup":
		if !state.stopped() {
			win.ExecJS("window.startListening?.()")
		}
	case "sandwich:stopListening":
		if state.setPaused(true) != nil {
			win.ExecJS("window.listeningError?.(true)")
		}
	case "sandwich:enableListening", "sandwich:verifyListening":
		if state.setPaused(false) != nil {
			win.ExecJS("window.listeningError?.(false)")
		} else if msg == "sandwich:verifyListening" {
			win.ExecJS("window.startListening?.(true)")
		} else {
			state.prepareListening()
			win.ExecJS("window.startListening?.()")
		}
	default:
		return false
	}
	return true
}
