//go:build !android

package wailsapi

import (
	"os"
	"path/filepath"
	"testing"
)

const firstOrigin = "https://first.example/"

func testConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)

	path, err := devicePath(firstOrigin)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(path), privateDir); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestExistingRegistration(t *testing.T) {
	path := testConfig(t)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if CanCreateKey(firstOrigin) {
		t.Fatal("既存のDBに対して端末鍵の再作成が許可された")
	}
}

func TestSeparateRegistration(t *testing.T) {
	path := testConfig(t)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if !CanCreateKey("https://second.example/") {
		t.Fatal("別の接続先の登録により初回登録が拒否された")
	}
}

func TestUnknownRegistration(t *testing.T) {
	if create, err := missing("invalid\x00path"); err == nil || create {
		t.Fatal("ファイルの有無を確認できない場合に作成を許可した")
	}
}
