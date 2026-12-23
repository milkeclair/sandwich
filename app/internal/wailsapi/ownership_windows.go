package wailsapi

import (
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"golang.org/x/sys/windows"
)

func lockReceiver(file *os.File) error {
	err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return signaling.ErrInUse
	}

	return err
}
