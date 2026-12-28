//go:build windows && amd64

package winconsole

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

// ConsoleImage は管理者が Program Files に導入した実行ファイルを固定する。
type ConsoleImage struct {
	mu   sync.Mutex
	path string
	file windows.Handle
	dir  windows.Handle
}

func OpenConsoleHost() (*ConsoleImage, error) {
	return openConsoleImage("Sandwich.exe")
}

func OpenConsoleHelper() (*ConsoleImage, error) {
	return openConsoleImage("SandwichConsoleInput.exe")
}

func (image *ConsoleImage) Close() error {
	image.mu.Lock()
	defer image.mu.Unlock()

	if image.file == 0 {
		return nil
	}

	err := errors.Join(windows.CloseHandle(image.file), windows.CloseHandle(image.dir))
	image.file, image.dir = 0, 0

	return err
}

func (image *ConsoleImage) Path() string { return image.path }

// MatchesProcess は起動時に取得し、保持しているプロセスハンドルを確認する。
func (image *ConsoleImage) MatchesProcess(process windows.Handle) bool {
	image.mu.Lock()
	defer image.mu.Unlock()

	if image.file == 0 || !processAlive(process) {
		return false
	}

	var path [windows.MAX_PATH]uint16

	size := uint32(len(path))
	if windows.QueryFullProcessImageName(process, 0, &path[0], &size) != nil {
		return false
	}

	return sameLocalImage(image.path, windows.UTF16ToString(path[:])) && processAlive(process)
}

func openConsoleImage(executable string) (*ConsoleImage, error) {
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return nil, err
	}

	if !localFixedDrive(root) {
		return nil, os.ErrPermission
	}

	directory := filepath.Join(root, "Sandwich")

	const isDirectory = true

	dir, err := openInstalledPath(directory, isDirectory)
	if err != nil {
		return nil, err
	}

	path := filepath.Join(directory, executable)

	file, err := openInstalledPath(path, !isDirectory)
	if err != nil {
		_ = windows.CloseHandle(dir)

		return nil, err
	}

	image := &ConsoleImage{path: path, file: file, dir: dir}
	if err := verifyExecutable(image); err != nil {
		_ = image.Close()

		return nil, err
	}

	return image, nil
}

func openInstalledPath(path string, directory bool) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	flags := uint32(windows.FILE_FLAG_OPEN_REPARSE_POINT)
	if directory {
		flags |= windows.FILE_FLAG_BACKUP_SEMANTICS
	}

	access := uint32(windows.GENERIC_READ)
	share := uint32(windows.FILE_SHARE_READ)

	if directory {
		access = windows.READ_CONTROL | windows.FILE_READ_ATTRIBUTES
		share |= windows.FILE_SHARE_WRITE
	}

	handle, err := windows.CreateFile(name, access, share, nil, windows.OPEN_EXISTING, flags, 0)
	if err != nil {
		return 0, err
	}

	if !installedIdentity(handle, installedPath{path: path, directory: directory}) || !protectedInstall(handle) {
		_ = windows.CloseHandle(handle)

		return 0, os.ErrPermission
	}

	return handle, nil
}

type installedPath struct {
	path      string
	directory bool
}

func installedIdentity(handle windows.Handle, expected installedPath) bool {
	path, directory := expected.path, expected.directory

	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(handle, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return false
	}

	if (info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != directory {
		return false
	}

	var canonical [windows.MAX_PATH]uint16
	length, err := windows.GetFinalPathNameByHandle(handle, &canonical[0], uint32(len(canonical)), 0)

	return err == nil && length < uint32(len(canonical)) && sameLocalImage(path, windows.UTF16ToString(canonical[:]))
}

func sameLocalImage(want, actual string) bool {
	actual = strings.TrimPrefix(actual, `\\?\`)

	return filepath.IsAbs(actual) && strings.EqualFold(filepath.Clean(want), filepath.Clean(actual))
}

func localFixedDrive(path string) bool {
	volume := filepath.VolumeName(path)
	if len(volume) != 2 || volume[1] != ':' || !filepath.IsAbs(path) {
		return false
	}

	root, err := windows.UTF16PtrFromString(volume + `\`)

	return err == nil && windows.GetDriveType(root) == windows.DRIVE_FIXED
}
