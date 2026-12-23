package wailsapi

import "context"

// StartHost は許可済みの要求と照合し、共有の開始を一度だけ認めます。
func (d *Devices) StartHost(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	check := &d.connection.comparison
	if d.closed || check.side.viewer || !check.consent.allowed || check.progress.started || id == "" || id != check.side.local {
		return false
	}

	// OSの画面共有ダイアログを開いている間に許可が取り消されることがある。
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()

	if d.recheck(ctx) != nil || !check.live() {
		*check = comparison{}

		return false
	}

	check.progress.started = true

	return true
}

func (check *comparison) ready() bool {
	return !check.side.viewer && !check.consent.allowed && check.proof.checked && (check.consent.manual || check.consent.automatic)
}
