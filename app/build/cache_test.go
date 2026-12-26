package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const library = "example.a"

func cacheFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, library), []byte("archive"), privateFile); err != nil {
		t.Fatal(err)
	}

	if err := cache([]string{"seal", root}); err != nil {
		t.Fatal(err)
	}

	return root
}

func TestCacheInstall(t *testing.T) {
	root := t.TempDir()

	stage := filepath.Join(root, ".build")
	if err := os.CopyFS(stage, os.DirFS(cacheFixture(t))); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(root, strings.Repeat("a", 64))
	if err := cache([]string{"install", stage, dest}); err != nil {
		t.Fatal(err)
	}

	if err := verify(dest); err != nil {
		t.Fatal(err)
	}
}

func TestCacheCorrupt(t *testing.T) {
	root := cacheFixture(t)
	if err := os.WriteFile(filepath.Join(root, library), []byte("broken"), privateFile); err != nil {
		t.Fatal(err)
	}

	if verify(root) == nil {
		t.Fatal("破損を見逃した")
	}
}

func TestCacheMissing(t *testing.T) {
	root := cacheFixture(t)
	if err := os.Remove(filepath.Join(root, library)); err != nil {
		t.Fatal(err)
	}

	if verify(root) == nil {
		t.Fatal("削除を見逃した")
	}
}

func TestCacheExtra(t *testing.T) {
	root := cacheFixture(t)
	if err := os.WriteFile(filepath.Join(root, "other.a"), []byte("extra"), privateFile); err != nil {
		t.Fatal(err)
	}

	if verify(root) == nil {
		t.Fatal("追加を見逃した")
	}
}

func TestCacheLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windowsはシンボリックリンク作成に追加権限が必要")
	}

	root := cacheFixture(t)
	if err := os.Symlink(library, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}

	if cache([]string{"seal", root}) == nil {
		t.Fatal("リンクを登録した")
	}
}
