//go:build !android

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func loginState(t *testing.T) *runtimeState {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("AppData", root)
	t.Setenv("SANDWICH_RESTART", "")

	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}

	rel, err := filepath.Rel(root, config)
	if err != nil || !filepath.IsLocal(rel) {
		t.Fatal("設定を隔離できません", err)
	}

	desktop := &runtimeState{file: filepath.Join(config, "sandwich", "endpoint")}
	t.Cleanup(desktop.shutdown)

	return desktop
}

func TestLoginMissing(t *testing.T) {
	desktop := loginState(t)
	if desktop.launch([]string{"sandwich", "--on-login"}, target) {
		t.Fatal("未設定の端末で画面を開きました")
	}

	if _, err := os.Stat(filepath.Dir(desktop.file)); !os.IsNotExist(err) {
		t.Fatal("未設定の端末に保存先を作りました")
	}
}

func TestLoginUnregistered(t *testing.T) {
	desktop := loginState(t)
	if err := save(desktop.file, target); err != nil {
		t.Fatal(err)
	}

	if desktop.launch([]string{"sandwich", "--on-login"}, "") {
		t.Fatal("受信登録のない端末で起動しました")
	}

	entries, err := os.ReadDir(filepath.Dir(desktop.file))
	if err != nil || len(entries) != 1 || entries[0].Name() != "endpoint" {
		t.Fatal("新規登録の保存先が作成されました", err)
	}
}

func TestLoginPaused(t *testing.T) {
	desktop := loginState(t)
	if err := save(desktop.file, target); err != nil {
		t.Fatal(err)
	}

	desktop.useEndpoint(target)

	if err := desktop.host.SetPaused(true); err != nil {
		t.Fatal(err)
	}

	desktop.host.Close()

	if desktop.launch([]string{"sandwich", "--on-login"}, "") {
		t.Fatal("受信停止中に起動しました")
	}

	if !desktop.host.Stopped() {
		t.Fatal("停止設定が解除されました")
	}
}

func TestLoginManual(t *testing.T) {
	desktop := loginState(t)
	if !desktop.launch([]string{"sandwich"}, "") || desktop.origin != "" {
		t.Fatal("手動起動で初期設定に進めません")
	}
}

func TestLoginArgs(t *testing.T) {
	desktop := loginState(t)
	if desktop.launch([]string{"sandwich", "--on-login", target}, "") || desktop.origin != "" {
		t.Fatal("引数で仲介先を指定できました")
	}
}

func TestRDPSessionRejectsOtherArguments(t *testing.T) {
	var desktop runtimeState
	if desktop.launch([]string{"sandwich", "--rdp-session", "--on-login"}, target) || desktop.origin != "" || desktop.rdpSession {
		t.Fatal("標準 RDP 受付を別の起動モードと組み合わせました")
	}
}
