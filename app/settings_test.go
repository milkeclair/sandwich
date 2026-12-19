package main

import (
	"path/filepath"
	"testing"
)

func TestFirstRun(t *testing.T) {
	if configured(filepath.Join(t.TempDir(), "url"), "") != "" {
		t.Fatal("未設定で外部接続")
	}
}

func TestPreset(t *testing.T) {
	if configured(filepath.Join(t.TempDir(), "url"), "wss://test.example") != target {
		t.Fatal("既定値が使用されない")
	}
}

func TestOverride(t *testing.T) {
	file := filepath.Join(t.TempDir(), "url")
	if err := save(file, target); err != nil {
		t.Fatal(err)
	}
	if configured(file, "https://old.example/") != target {
		t.Fatal("手動設定が使用されない")
	}
}

func TestInsecure(t *testing.T) {
	if address("http://example.com") != "" {
		t.Fatal("HTTPを許可")
	}
}

func TestCredentials(t *testing.T) {
	if address("https://a:b@example.com/") != "" {
		t.Fatal("認証情報入りURLを許可")
	}
}

func TestPath(t *testing.T) {
	if address("https://example.com/page") != "" {
		t.Fatal("パス付きURLを許可")
	}
}

func TestPersistPreset(t *testing.T) {
	file := filepath.Join(t.TempDir(), "endpoint")
	configured(file, target)
	if configured(file, "https://changed.example/") != target {
		t.Fatal("更新時に仲介先が変わった")
	}
}
