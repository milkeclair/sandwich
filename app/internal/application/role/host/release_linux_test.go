//go:build linux && !android && cgo && integration

package host

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

func connections(t *testing.T, bus *dbus.Conn) int {
	t.Helper()
	var names []string

	if err := bus.BusObject().CallWithContext(t.Context(), "org.freedesktop.DBus.ListNames", 0).Store(&names); err != nil {
		t.Fatal(err)
	}

	count := 0

	for _, name := range names {
		if strings.HasPrefix(name, ":") {
			count++
		}
	}

	return count
}

func remoteBus(t *testing.T) *dbus.Conn {
	t.Helper()
	cast := startCast(t)
	t.Setenv("XDG_CURRENT_DESKTOP", "")
	t.Setenv("DBUS_SYSTEM_BUS_ADDRESS", os.Getenv("DBUS_SESSION_BUS_ADDRESS"))

	methods := map[string]string{"SelectSources": "SelectDevices"}
	if err := cast.bus.ExportWithMap(cast, methods, path, "org.freedesktop.portal.RemoteDesktop"); err != nil {
		t.Fatal(err)
	}

	return cast.bus
}

func sharedConnections(t *testing.T, bus *dbus.Conn) int {
	t.Helper()

	desk := &desktop{local: testID}
	if reason := desk.open(t.Context()); reason != "" {
		t.Fatal(reason)
	}

	defer func() { desk.close() }()

	stream := broadcast{desk: desk, screens: desk.screens()}
	if reason := stream.desk.activate(t.Context(), stream.screens); reason != "" {
		t.Fatal(reason)
	}

	return connections(t, bus)
}

func TestPortalRelease(t *testing.T) {
	bus := remoteBus(t)
	before := connections(t, bus)

	opened := sharedConnections(t, bus)
	if opened != before+2 {
		t.Fatal("画面と入力の2接続を確認できません", before, opened)
	}

	deadline := time.Now().Add(time.Second)
	for connections(t, bus) != before {
		if time.Now().After(deadline) {
			t.Fatalf("切断後もD-Bus接続が残りました。開始前 %d、共有中 %d、終了後 %d", before, opened, connections(t, bus))
		}

		time.Sleep(time.Millisecond)
	}

	t.Logf("接続数は開始前 %d、共有中 %d、終了後 %d", before, opened, connections(t, bus))
}
