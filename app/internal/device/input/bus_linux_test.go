//go:build linux && !android && cgo

package input

import (
	"errors"
	"net"
	"path/filepath"
	"testing"
)

func TestLoginBus(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	t.Setenv("DBUS_SYSTEM_BUS_ADDRESS", "unix:path="+missing)

	bus, err := connectLogin()
	if err == nil {
		_ = bus.Close()

		return
	}

	// システムバスのない検査環境でも、どのソケットを照会したかは確認できる。
	var attempt *net.OpError
	if !errors.As(err, &attempt) || attempt.Addr == nil || attempt.Addr.String() != "/run/dbus/system_bus_socket" {
		t.Fatal("OS標準のログイン管理サービスを照会できません", err)
	}
}
