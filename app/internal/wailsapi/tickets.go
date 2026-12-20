package wailsapi

import "github.com/milkeclair/sandwich/app/internal/security/keystore"

// Cached は更新確認からOSの鍵利用ダイアログを開かないよう、読み込み済みの鍵だけを使います。
func (d *Devices) Cached() (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || len(d.key) == 0 {
		return "", keystore.ErrLocked
	}
	return (keystore.Tickets{Dir: d.dir, Key: d.key}).Read()
}

// Read は端末鍵を画面に渡さず認証結果を復元する。
func (d *Devices) Read() (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.open(); err != nil {
		return "", err
	}
	return (keystore.Tickets{Dir: d.dir, Key: d.key}).Read()
}

// Write は端末鍵を保持している間だけ認証結果を更新する。
func (d *Devices) Write(value string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.open(); err != nil {
		return err
	}
	return (keystore.Tickets{Dir: d.dir, Key: d.key}).Write(value)
}
