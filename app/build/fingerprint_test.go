package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestSystemFileFingerprint(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windowsはシンボリックリンク作成に追加権限が必要")
	}

	root := t.TempDir()
	etc := filepath.Join(root, "etc")

	if err := os.Mkdir(etc, privateDir); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(root, "os-release")
	content := []byte("VERSION_ID=24.04\n")

	if err := os.WriteFile(file, content, privateFile); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(etc, "os-release")
	if err := os.Symlink("../os-release", link); err != nil {
		t.Fatal(err)
	}

	var list inputs
	if err := list.systemFile(link); err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(list, inputs{link, digest(content)}) {
		t.Fatal(list)
	}
}
