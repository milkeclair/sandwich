//go:build linux && !android

package update

import "golang.org/x/sys/unix"

func swap(current, next string) error {
	return unix.Renameat2(unix.AT_FDCWD, current, unix.AT_FDCWD, next, unix.RENAME_EXCHANGE)
}
