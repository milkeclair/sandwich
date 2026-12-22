//go:build darwin

package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func launcher(app string) string { return filepath.Join(app, "Contents", "MacOS", "sandwich") }

func installed() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}

	app := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	if filepath.Base(app) != "sandwich.app" || launcher(app) != path || strings.HasPrefix(app, "/Volumes/") {
		return "", errInvalid
	}

	return app, nil
}

func prepare(current, path string) (string, error) {
	dir := filepath.Dir(path)
	if err := exec.Command("/usr/bin/ditto", "-x", "-k", path, dir).Run(); err != nil {
		return "", err
	}

	next := filepath.Join(dir, "sandwich.app")
	raw, err := exec.Command("/usr/bin/codesign", "-d", "-r-", current).Output()

	requirement, ok := strings.CutPrefix(strings.TrimSpace(string(raw)), "designated => ")
	if err != nil || !ok || !strings.Contains(requirement, "certificate") {
		return "", errInvalid
	}

	return next, exec.Command("/usr/bin/codesign", "--verify", "--strict", "-R="+requirement, next).Run()
}

func swap(current, next string) error { return unix.RenamexNp(current, next, unix.RENAME_SWAP) }
