package receiver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

const (
	privateDir  = 0o700
	privateFile = 0o600
)

// Listen は登録済み端末の受付を開始する。更新中は新版の起動成功を待つ。
func (h *Host) Listen() {
	if runtime.GOOS == "android" || os.Getenv("SANDWICH_RESTART") == "1" || h.Session == nil || h.Stopped() || h.Session.Busy() {
		return
	}

	h.Signals.Listen(context.Background())
}

// Stopped は停止設定を確認できないときも受付を抑止する。
func (h *Host) Stopped() bool {
	if h.paused || h.marker == "" {
		return true
	}

	_, err := os.Lstat(h.marker)

	return !errors.Is(err, os.ErrNotExist)
}

// SetPaused は共有中の受信停止も即時に反映する。
func (h *Host) SetPaused(paused bool) error {
	if h.Session == nil {
		return os.ErrClosed
	}

	file := h.marker
	if !paused {
		if err := clearStop(file); err != nil {
			return err
		}

		h.paused = false
		h.Signals.SetPaused(false)

		return nil
	}

	// 設定を書き込めない場合も、起動中の受付と再試行はここで止める。
	h.paused = true
	h.Signals.SetPaused(true)
	h.Session.Interrupt()

	if h.admin != nil {
		h.admin.cancelPending()
	}

	return persistStop(file)
}

func persistStop(file string) error {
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

func clearStop(file string) error {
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

	return nil
}
