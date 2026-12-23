//go:build darwin || (linux && !android)

package update

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// 本体は交換されるため、更新中も同じ親ディレクトリをロックする。
func exclusive(current string) (func(), error) {
	dir, err := os.Open(filepath.Dir(current))
	if err != nil {
		return nil, err
	}

	release := func() { _ = dir.Close() }
	if err := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		release()

		return nil, err
	}

	return release, nil
}

// Unix では実行中も旧版を削除できる。
func afterExit(string) {}
