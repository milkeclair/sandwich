//go:build linux && !android

package wailsapi

import (
	"os"
	"path/filepath"
	"testing"
)

func detachRegistration(t *testing.T, dir string) {
	t.Helper()

	path := filepath.Join(dir, "devices.db")
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
}

func TestDetachedStandby(t *testing.T) {
	_, service := sharedRegistration(t)
	detachRegistration(t, service.profile.tickets.Dir)

	if receiver, err := service.Standby(t.Context()); err != nil || receiver != nil {
		t.Fatal("移動済みの登録DBで復旧受付を開始しました")
	}
}

func TestDetachedResume(t *testing.T) {
	_, service := sharedRegistration(t)

	receiver, err := service.Standby(t.Context())
	if err != nil || receiver == nil {
		t.Fatal(err)
	}

	detachRegistration(t, service.profile.tickets.Dir)

	if _, err := receiver.Sign(t.Context(), sampleNonce); err == nil {
		t.Fatal("登録DBを失った後も受付の再開要求に署名しました")
	}
}

func TestDetachedReplacement(t *testing.T) {
	_, service := sharedRegistration(t)
	path := filepath.Join(service.profile.tickets.Dir, "devices.db")

	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	detachRegistration(t, service.profile.tickets.Dir)

	dir, err := os.OpenRoot(service.profile.tickets.Dir)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = dir.Close() }()

	if err := dir.WriteFile("devices.db", original, privateFile); err != nil {
		t.Fatal(err)
	}

	if receiver, err := service.Standby(t.Context()); err != nil || receiver != nil {
		t.Fatal("同じパスの別ファイルで以前の許可を使用しました")
	}
}

func TestDetachedWritable(t *testing.T) {
	_, service := sharedRegistration(t)
	path := filepath.Join(service.profile.tickets.Dir, "devices.db")

	if err := os.Chmod(path, 0o660); err != nil {
		t.Fatal(err)
	}

	if receiver, err := service.Standby(t.Context()); err != nil || receiver != nil {
		t.Fatal("他のユーザーも変更できる登録DBを使用しました")
	}
}
