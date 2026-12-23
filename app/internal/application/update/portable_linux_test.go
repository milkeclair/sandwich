//go:build linux && !android

package update

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAppImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sandwich.AppImage")
	if err := os.WriteFile(path, nil, executable); err != nil {
		t.Fatal(err)
	}

	t.Setenv("APPIMAGE", path)

	if current, err := installed(); err != nil || current != path {
		t.Fatal(current, err)
	}
}

func TestLinkedImage(t *testing.T) {
	dir := t.TempDir()

	file := filepath.Join(dir, "other")
	if err := os.WriteFile(file, nil, executable); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "sandwich.AppImage")
	if err := os.Symlink(file, path); err != nil {
		t.Fatal(err)
	}

	t.Setenv("APPIMAGE", path)

	if _, err := installed(); !errors.Is(err, errInvalid) {
		t.Fatal(err)
	}
}
