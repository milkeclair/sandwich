package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

// Saved は手動の更新確認時に既存の登録だけを開く。
func (d *Devices) Saved() (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.load(context.Background(), existingOnly); err != nil || len(d.profile.key) == 0 {
		return "", keystore.ErrLocked
	}

	return signaling.Stored(d.profile.origin, d.profile.tickets)
}

// Cached は更新確認からOSの鍵利用ダイアログを開かないよう、読み込み済みの鍵だけを使います。
func (d *Devices) Cached() (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed || len(d.profile.key) == 0 {
		return "", keystore.ErrLocked
	}

	return signaling.Stored(d.profile.origin, d.profile.tickets)
}

// Read は端末鍵を画面に渡さず認証結果を復元する。
func (d *Devices) Read() (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.open(); err != nil {
		return "", err
	}

	return signaling.Stored(d.profile.origin, d.profile.tickets)
}

// Write は端末鍵を保持している間だけ認証結果を更新する。
func (d *Devices) Write(value string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.open(); err != nil {
		return err
	}

	return d.profile.tickets.Write(value)
}
