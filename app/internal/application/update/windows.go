//go:build windows

package update

import (
	"errors"
	"os"
	"path/filepath"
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
