package wailsapi

import "github.com/milkeclair/sandwich/app/internal/device/rdphost"

func recoveryNotice() string {
	// 設定画面を開く時点では本人がサインインしているため、受付時の画面判定は行わない。
	if err := rdphost.Check(); err != nil {
		return err.Error() + "。"
	}

	return ""
}
