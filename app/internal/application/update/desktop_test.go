//go:build !android

package update

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestMissingPackage(t *testing.T) {
	dir := t.TempDir()

	current := filepath.Join(dir, "app")
	if err := os.WriteFile(current, []byte("old"), privateFile); err != nil {
		t.Fatal(err)
	}

	if _, err := replace(t.Context(), replacement{current: current, path: filepath.Join(dir, "missing")}); err == nil {
		t.Fatal("更新失敗を検出できません")
	}

	got, err := os.ReadFile(current)
	if err != nil || string(got) != "old" {
		t.Fatal("旧版を復元できません")
	}
}

func TestBrokenPackage(t *testing.T) {
	dir := t.TempDir()
	current := filepath.Join(dir, "app")
	next := filepath.Join(dir, "next")

	if err := os.WriteFile(current, []byte("old"), privateFile); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(next, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	if _, err := replace(t.Context(), replacement{current: current, path: next}); err == nil {
		t.Fatal("起動失敗を検出できません")
	}

	got, err := os.ReadFile(current)
	if err != nil || string(got) != "old" {
		t.Fatal("旧版を復元できません")
	}
}

func TestConcurrentUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app")

	release, err := exclusive(path)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	if unlock, err := exclusive(path); err == nil {
		unlock()
		t.Fatal("同時に交換できてしまいます")
	}
}

func TestChangedFile(t *testing.T) {
	dir := t.TempDir()

	current := filepath.Join(dir, "app")
	if err := os.WriteFile(current, []byte("old"), privateFile); err != nil {
		t.Fatal(err)
	}

	original, err := os.Stat(current)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "package")
	if err := os.WriteFile(path, []byte("changed"), privateFile); err != nil {
		t.Fatal(err)
	}

	sum := sha256.Sum256([]byte("new"))

	pkg := downloaded{current: current, original: original, path: path, digest: hex.EncodeToString(sum[:])}
	if err := pkg.validate(); err == nil {
		t.Fatal("取得後に変わったファイルを許可")
	}
}

func TestUnchangedFile(t *testing.T) {
	dir := t.TempDir()

	current := filepath.Join(dir, "app")
	if err := os.WriteFile(current, []byte("old"), privateFile); err != nil {
		t.Fatal(err)
	}

	original, err := os.Stat(current)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "package")
	if err := os.WriteFile(path, []byte("new"), privateFile); err != nil {
		t.Fatal(err)
	}

	sum := sha256.Sum256([]byte("new"))

	pkg := downloaded{current: current, original: original, path: path, digest: hex.EncodeToString(sum[:])}
	if err := pkg.validate(); err != nil {
		t.Fatal(err)
	}
}
