package wailsapi

import "github.com/milkeclair/sandwich/app/internal/transport/signaling"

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
