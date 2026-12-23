//go:build darwin || linux

package wailsapi

import (
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"golang.org/x/sys/unix"
)

func lockReceiver(file *os.File) error {
	err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return signaling.ErrInUse
	}

	return err
}
