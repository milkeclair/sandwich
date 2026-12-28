//go:build linux && !android

package update

import (
	"os"
	"testing"
)

func TestInstalledExecutable(t *testing.T) {
	t.Setenv("APPIMAGE", "/tmp/other")

	path, err := installed()
	if err != nil {
		t.Fatal(err)
	}

	actual, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}

	running, err := os.Stat("/proc/self/exe")
	if err != nil {
		t.Fatal(err)
	}

	if !actual.Mode().IsRegular() || !os.SameFile(actual, running) {
		t.Fatal(path)
	}
}
