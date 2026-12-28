package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

func standbyFile(t *testing.T) string {
	t.Helper()
	t.Setenv("SANDWICH_RESTART", "")

	file := filepath.Join(t.TempDir(), "endpoint")
	if err := save(file, target); err != nil {
		t.Fatal(err)
	}

	return file
}

func TestStandbyLogin(t *testing.T) {
	file := standbyFile(t)
	called := false

	err := runStandby(startup{args: []string{"sandwich", "--standby"}, file: file}, func(ctx context.Context, config, origin string) error {
		called = config == file && origin == target && ctx.Err() == nil

		return rdphost.ErrSignedIn
	})
	if err != nil || !called {
		t.Fatal("本人の設定で起動してサインインで終了できません", err)
	}
}

func TestStandbyStop(t *testing.T) {
	err := runStandby(startup{args: []string{"sandwich", "--standby"}, file: standbyFile(t)}, func(context.Context, string, string) error { return os.ErrPermission })
	if !errors.Is(err, os.ErrPermission) {
		t.Fatal("受付の拒否を正常終了として処理しました", err)
	}
}

func TestStandbyMissing(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")
	file := filepath.Join(t.TempDir(), "endpoint")

	err := runStandby(startup{args: []string{"sandwich", "--standby"}, file: file}, nil)
	if _, stat := os.Stat(file); !errors.Is(err, os.ErrInvalid) || !errors.Is(stat, os.ErrNotExist) {
		t.Fatal("未設定の端末に新しい仲介先を作成しました", err, stat)
	}
}

func TestStandbyInvalid(t *testing.T) {
	file := standbyFile(t)
	if err := save(file, "http://example.org/"); err != nil {
		t.Fatal(err)
	}

	if !errors.Is(runStandby(startup{args: []string{"sandwich", "--standby"}, file: file}, nil), os.ErrInvalid) {
		t.Fatal("平文の仲介先で受付を開始しました")
	}
}

func TestStandbyArgs(t *testing.T) {
	if !errors.Is(runStandby(startup{args: []string{"sandwich", "--standby", "https://example.org/"}, file: standbyFile(t)}, nil), os.ErrInvalid) {
		t.Fatal("追加引数を受け付けました")
	}
}

func TestStandbyPhysicalSignInFlag(t *testing.T) {
	file := standbyFile(t)
	called := false

	run := func(_ context.Context, config, origin string) error {
		called = config == file && origin == target

		return rdphost.ErrSignedIn
	}
	if err := runStandby(startup{args: []string{"sandwich", physicalStandbyFlag}, file: file}, run); err != nil || !called {
		t.Fatal("物理サインインの受付を既存の設定で開始できなかった", err)
	}

	args := []string{"sandwich", standbyFlag, physicalStandbyFlag}
	if err := runStandby(startup{args: args, file: file}, nil); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("標準 RDP と物理サインインを同時に選べました", err)
	}
}

func TestStandbyRestart(t *testing.T) {
	file := standbyFile(t)
	t.Setenv("SANDWICH_RESTART", "1")

	if !errors.Is(runStandby(startup{args: []string{"sandwich", "--standby"}, file: file}, nil), os.ErrInvalid) {
		t.Fatal("通常版の更新中に復旧受付を開始しました")
	}
}
