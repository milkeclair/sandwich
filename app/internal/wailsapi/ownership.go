package wailsapi

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const (
	privateFile  = 0o600
	handoffLimit = 5 * time.Second
	lockInterval = 100 * time.Millisecond
)

// 呼び出し元が d.mu を保持する。受信停止後も別プロセスが勝手に受付を
// 再開しないよう、仲介接続の寿命ではなく端末登録を閉じるまで保持する。
func (d *Devices) reserve(ctx context.Context) error {
	if d.reservation != nil {
		return nil
	}
	file, err := os.OpenFile(filepath.Join(d.tickets.Dir, "receiver.lock"), os.O_RDWR|os.O_CREATE, privateFile)
	if err != nil {
		return err
	}
	err = lockReceiver(file)
	if d.handoff && errors.Is(err, signaling.ErrInUse) {
		// 新版が起動成功を通知した後に旧版が終了する。
		err = waitReceiver(ctx, file)
	}
	d.handoff = false
	if err != nil {
		_ = file.Close()
		return err
	}
	d.reservation = file
	return nil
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
