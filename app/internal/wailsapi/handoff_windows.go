//go:build windows

package wailsapi

import (
	"os"
	"path/filepath"
)

// RecoveryActive は同じ登録先のログイン前受付が動いているかを確認する。
func RecoveryActive(origin string) bool {
	path, err := devicePath(origin)
	if err != nil {
		return false
	}

	dir, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return false
	}

	defer func() { _ = dir.Close() }()

	return recovering(dir)
}
