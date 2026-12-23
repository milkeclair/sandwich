//go:build windows

package keystore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const (
	createKeyFile = true
	existingOnly  = false
)

func TestMissingDeviceKey(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir, existingOnly); !errors.Is(err, ErrLocked) {
		t.Fatal("既存の端末鍵がないのに読み取りが成功した", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "device.dpapi")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("読み取りだけの処理で端末鍵を保存した", err)
	}
}

func TestReopenDeviceKey(t *testing.T) {
	dir := t.TempDir()

	key, err := Load(dir, createKeyFile)
	if err != nil {
		t.Fatal(err)
	}

	next, err := Load(dir, existingOnly)
	if err != nil || !key.Equal(next) {
		t.Fatal("保存した端末鍵が復元されなかった", err)
	}
}
