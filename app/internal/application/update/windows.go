//go:build windows

package update

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"time"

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

// Windows は実行中の旧EXEの削除を拒む。起動を通知する前に親のハンドルを取得する。
func afterExit(stage string) {
	if !regexp.MustCompile(`^\.sandwich-[0-9]{1,10}$`).MatchString(stage) {
		return
	}
	path, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Join(filepath.Dir(path), stage)
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return
	}
	old := filepath.Join(dir, "package")
	original, err := os.Lstat(old)
	if err != nil || !original.Mode().IsRegular() {
		return
	}
	parent, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(os.Getppid()))
	if err != nil {
		return
	}
	go func() {
		defer func() { _ = windows.CloseHandle(parent) }()
		result, err := windows.WaitForSingleObject(parent, uint32(launchLimit/time.Millisecond))
		if err != nil || result != windows.WAIT_OBJECT_0 {
			return
		}
		latest, err := os.Lstat(old)
		if err == nil && os.SameFile(original, latest) && os.Remove(old) == nil {
			_ = os.Remove(dir)
		}
	}()
}
