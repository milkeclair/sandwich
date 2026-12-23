//go:build windows

package update

import (
	"errors"
	"math"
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

	dir, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return
	}

	original, err := previousFile(dir, stage)
	if err != nil {
		_ = dir.Close()

		return
	}

	parent, err := openParent()
	if err != nil {
		_ = dir.Close()

		return
	}

	go cleanup{dir: dir, stage: stage, original: original}.wait(parent)
}

func openParent() (windows.Handle, error) {
	pid := os.Getppid()
	if pid <= 0 || pid > math.MaxUint32 {
		return 0, errInvalid
	}

	return windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
}

type cleanup struct {
	dir      *os.Root
	stage    string
	original os.FileInfo
}

func (job cleanup) wait(parent windows.Handle) {
	dir := job.dir
	defer func() { _ = windows.CloseHandle(parent); _ = dir.Close() }()

	result, err := windows.WaitForSingleObject(parent, uint32(launchLimit/time.Millisecond))
	if err != nil || result != windows.WAIT_OBJECT_0 {
		return
	}

	old := filepath.Join(job.stage, "package")

	latest, err := dir.Lstat(old)
	if err == nil && os.SameFile(job.original, latest) && dir.Remove(old) == nil {
		_ = dir.Remove(job.stage)
	}
}

func previousFile(dir *os.Root, stage string) (os.FileInfo, error) {
	info, err := dir.Lstat(stage)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errInvalid
	}

	original, err := dir.Lstat(filepath.Join(stage, "package"))
	if err != nil || !original.Mode().IsRegular() {
		return nil, errInvalid
	}

	return original, nil
}
