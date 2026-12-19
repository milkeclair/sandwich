//go:build windows || (linux && !android)

package update

import (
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
	if !filepath.IsAbs(path) || filepath.Base(path) != "sandwich.AppImage" {
		return "", errInvalid
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", errInvalid
	}
	return path, nil
}

func prepare(_, path string) (string, error) {
	return path, os.Chmod(path, executable)
}
