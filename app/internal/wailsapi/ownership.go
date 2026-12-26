package wailsapi

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const (
	privateFile  = 0o600
	handoffLimit = 5 * time.Second
	lockInterval = 100 * time.Millisecond
)

// NewHostDevices は通常画面の起動時に復旧用の受付から引き継ぐ。
func NewHostDevices(origin, marker string) *Devices {
	devices := NewDevices(origin)
	devices.ownership.marker = marker
	devices.ownership.handoff = devices.ownership.handoff || runtime.GOOS == "windows" || runtime.GOOS == "linux"

	return devices
}

// NewRDPHostDevices は通常のOS保管鍵を使い、既存の復旧許可と停止設定を適用する。
func NewRDPHostDevices(origin, marker string) *Devices {
	devices := NewHostDevices(origin, marker)
	devices.ownership.standby = true

	return devices
}

// 呼び出し元が d.mu を保持する。受信停止後も別プロセスが勝手に受付を
// 再開しないよう、仲介接続の寿命ではなく端末登録を閉じるまで保持する。
func (d *Devices) reserve(ctx context.Context) error {
	if d.ownership.reservation != nil {
		return nil
	}

	dir, err := os.OpenRoot(d.profile.tickets.Dir)
	if err != nil {
		return err
	}

	defer func() { _ = dir.Close() }()

	file, err := dir.OpenFile("receiver.lock", os.O_RDWR|os.O_CREATE, privateFile)
	if err != nil {
		return err
	}

	if err = d.ownership.claim(ctx, dir, file); err != nil {
		_ = file.Close()

		return err
	}

	d.ownership.reservation = file

	return nil
}

func (o *ownership) claim(ctx context.Context, dir *os.Root, file *os.File) error {
	err := lockReceiver(file)
	if o.handoff && errors.Is(err, signaling.ErrInUse) {
		// 旧版の終了や現地サインインの検知が、通常画面の起動より遅れることがある。
		err = waitReceiver(ctx, file)
	}

	if !o.standby && errors.Is(err, signaling.ErrInUse) && recovering(dir) {
		err = signaling.ErrHandoff
	}

	o.handoff = false

	if err == nil && o.standby {
		o.recoveryLock, err = markRecovery(dir)
	}

	return err
}

func waitReceiver(ctx context.Context, file *os.File) error {
	deadline, cancel := context.WithTimeout(ctx, handoffLimit)
	defer cancel()
	ticker := time.NewTicker(lockInterval)
	defer ticker.Stop()

	for {
		select {
		case <-deadline.Done():
			return signaling.ErrInUse
		case <-ticker.C:
			if err := lockReceiver(file); !errors.Is(err, signaling.ErrInUse) {
				return err
			}
		}
	}
}

type reception struct {
	marker  string
	current func() bool
}

func (r reception) stopped() bool {
	if r.current != nil && !r.current() {
		return true
	}

	marker := r.marker
	if marker == "" {
		return false
	}

	dir, err := os.OpenRoot(filepath.Dir(marker))
	if err != nil {
		return true
	}

	defer func() { _ = dir.Close() }()

	_, err = dir.Lstat(filepath.Base(marker))

	return !os.IsNotExist(err)
}
