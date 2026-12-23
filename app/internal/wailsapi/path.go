package wailsapi

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func devicePath(origin string) (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	scope := sha256.Sum256([]byte(origin))

	return filepath.Join(root, "sandwich", fmt.Sprintf("%x", scope[:16]), "devices.db"), nil
}

// 鍵保管先だけが空の場合に別の端末IDで既存の登録を開かない。
func missing(path string) (bool, error) {
	_, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}

	return false, err
}

// CanCreateKey はAndroidがDBを開く前に新しい端末鍵を保存してよいか判定する。
func CanCreateKey(origin string) bool {
	path, err := devicePath(origin)
	if err != nil {
		return false
	}

	create, err := missing(path)

	return err == nil && create
}
