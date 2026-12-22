package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")
	const text = "情報 受付中\nエラー 接続失敗"
	result := exportLog(text, logLimit, func() (string, error) { return path, nil })

	contents, err := os.ReadFile(path)
	if err != nil || string(contents) != text || result != "saved" {
		t.Fatalf("%q %q %v", result, contents, err)
	}
}

func TestCancelExport(t *testing.T) {
	result := exportLog("情報", logLimit, func() (string, error) { return "", nil })
	if result != "cancelled" {
		t.Fatal(result)
	}
}

func TestExportFailure(t *testing.T) {
	result := exportLog("情報", logLimit, func() (string, error) { return t.TempDir(), nil })
	if result != "failed" {
		t.Fatal(result)
	}
}

func TestWindowsCancel(t *testing.T) {
	result := exportLog("情報", logLimit, func() (string, error) {
		return "", errors.New("cancelled by user")
	})
	if result != "cancelled" {
		t.Fatal(result)
	}
}

func TestDialogFailure(t *testing.T) {
	result := exportLog("情報", logLimit, func() (string, error) { return "", os.ErrPermission })
	if result != "failed" {
		t.Fatal(result)
	}
}

func TestMetricsExport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sandwich.jsonl")
	row := `{"fps":30,"drawn":30,"received":300,"intervalMs":1000,"width":1920,"height":1080}` + "\n"
	text := strings.Repeat(row, 900)
	result := exportLog(text, metricsLimit, func() (string, error) { return path, nil })

	contents, err := os.ReadFile(path)
	if result != "saved" || err != nil || string(contents) != text {
		t.Fatal("性能ログが欠落した", result, err)
	}
}

func TestMetricsLimit(t *testing.T) {
	result := exportLog(strings.Repeat("x", metricsLimit+1), metricsLimit, func() (string, error) { t.Fatal("上限超過で保存画面を開いた"); return "", nil })
	if result != "failed" {
		t.Fatal(result)
	}
}
