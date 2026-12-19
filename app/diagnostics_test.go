package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestExportLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")
	const text = "情報 受付中\nエラー 接続失敗"
	result := exportLog(text, func() (string, error) { return path, nil })
	data, err := os.ReadFile(path)
	if err != nil || string(data) != text || result != "saved" {
		t.Fatalf("%q %q %v", result, data, err)
	}
}

func TestCancelExport(t *testing.T) {
	result := exportLog("情報", func() (string, error) { return "", nil })
	if result != "cancelled" {
		t.Fatal(result)
	}
}

func TestExportFailure(t *testing.T) {
	result := exportLog("情報", func() (string, error) { return t.TempDir(), nil })
	if result != "failed" {
		t.Fatal(result)
	}
}

func TestWindowsCancel(t *testing.T) {
	result := exportLog("情報", func() (string, error) {
		return "", errors.New("cancelled by user")
	})
	if result != "cancelled" {
		t.Fatal(result)
	}
}

func TestDialogFailure(t *testing.T) {
	result := exportLog("情報", func() (string, error) { return "", os.ErrPermission })
	if result != "failed" {
		t.Fatal(result)
	}
}
