//go:build windows

package update

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func swap(current, next string) error {
	previous := filepath.Join(filepath.Dir(next), "previous")
	if err := os.Rename(current, previous); err != nil {
		return err
	}
	if err := os.Rename(next, current); err != nil {
		return errors.Join(err, os.Rename(previous, current))
	}
	if err := os.Rename(previous, next); err != nil {
		return errors.Join(err, os.Rename(current, next), os.Rename(previous, current))
	}
	return nil
}

func exclusive(_ string) (func(), error) {
	name, err := windows.UTF16PtrFromString(`Local\SandwichUpdate`)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if handle != 0 {
			_ = windows.CloseHandle(handle)
		}
		return nil, err
	}
	return func() { _ = windows.CloseHandle(handle) }, nil
}
