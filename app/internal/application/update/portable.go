//go:build windows || (linux && !android)

package update

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
)

const executable = 0o755

func launcher(path string) string { return path }

func installed() (string, error) {
	if runtime.GOOS == "windows" {
		return os.Executable()
	}

	path := os.Getenv("APPIMAGE")
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.Base(path) != "sandwich.AppImage" {
		return "", errInvalid
	}

	dir, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return "", errInvalid
	}

	defer func() { _ = dir.Close() }()

	info, err := dir.Lstat("sandwich.AppImage")
	if err != nil || !info.Mode().IsRegular() {
		return "", errInvalid
	}

	return path, nil
}

func (pkg downloaded) prepare(_ context.Context) (string, error) {
	path := pkg.path

	return path, os.Chmod(path, executable)
}
