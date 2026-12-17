//go:build linux && !android && cgo && integration

package input

import "testing"

func TestNoSession(t *testing.T) {
	t.Setenv("DBUS_SYSTEM_BUS_ADDRESS", "unix:path=/nonexistent/sandwich-test")
	d := newDevice()
	defer d.release()
	if d.safe() {
		t.Fatal("ログイン状態が不明のまま入力を許可した")
	}
}

func TestStopKey(t *testing.T) {
	if symbol("F12") != 0 {
		t.Fatal("停止キーを遠隔から送信できる")
	}
}
