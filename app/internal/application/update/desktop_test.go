//go:build !android

package update

import (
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
	if _, err := replace(current, filepath.Join(dir, "missing"), false); err == nil {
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
	if _, err := replace(current, next, false); err == nil {
		t.Fatal("起動失敗を検出できません")
	}
	got, err := os.ReadFile(current)
	if err != nil || string(got) != "old" {
		t.Fatal("旧版を復元できません")
	}
}
