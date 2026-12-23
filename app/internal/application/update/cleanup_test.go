//go:build windows

package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const (
	cleanupLimit = 10 * time.Second
	pollDelay    = 50 * time.Millisecond
)

// 旧版が自分自身を交換し、新版が起動通知後も実行を続ける順序を再現する。
func TestMain(m *testing.M) {
	if os.Getenv("SANDWICH_TEST_SWAP") != "1" {
		os.Exit(m.Run())
	}

	path, err := os.Executable()
	if err != nil {
		panic(err)
	}

	if restarted, _ := Ready(); restarted {
		waitCleanup(filepath.Dir(path))

		return
	}

	dir, err := os.MkdirTemp(filepath.Dir(path), ".sandwich-*")
	if err != nil {
		panic(err)
	}

	next := filepath.Join(dir, "package")
	if err := os.Rename(filepath.Join(filepath.Dir(path), "next.exe"), next); err != nil {
		panic(err)
	}

	if _, err := replace(context.Background(), replacement{current: path, path: next}); err != nil {
		panic(err)
	}

	_ = os.RemoveAll(dir)
}

func TestWindowsCleanup(t *testing.T) {
	dir := t.TempDir()

	prepareSwap(t, dir)
	current := filepath.Join(dir, "sandwich.exe")
	cmd := exec.CommandContext(t.Context(), current)
	cmd.Env = append(os.Environ(), "SANDWICH_TEST_SWAP=1")

	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}

	// 新版の終了後に判定し、テスト用EXEを残さない。
	until := time.Now().Add(cleanupLimit * 2)
	for time.Now().Before(until) {
		if err := os.Remove(current); err == nil {
			break
		}

		time.Sleep(pollDelay)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		t.Errorf("更新後にファイルが残っています: %s", entry.Name())
	}
}

func waitCleanup(dir string) {
	deadline := time.Now().Add(cleanupLimit)
	for time.Now().Before(deadline) {
		entries, err := os.ReadDir(dir)
		if err == nil && len(entries) == 1 {
			break
		}

		time.Sleep(pollDelay)
	}
}

func prepareSwap(t *testing.T, dir string) {
	t.Helper()

	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = root.Close() }()

	if err := root.WriteFile("sandwich.exe", binary, executable); err != nil {
		t.Fatal(err)
	}

	if err := root.WriteFile("next.exe", binary, executable); err != nil {
		t.Fatal(err)
	}
}
