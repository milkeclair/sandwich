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
		if !strings.HasPrefix(name, ":") {
			continue
		}

		var pid uint32
		if err := bus.BusObject().CallWithContext(t.Context(), "org.freedesktop.DBus.GetConnectionUnixProcessID", 0, name).Store(&pid); err == nil && int64(pid) == int64(os.Getpid()) {
			count++
		}
	}

	return count
}

func remoteBus(t *testing.T) *dbus.Conn {
	t.Helper()
	cast := startCast(t)
	t.Setenv("XDG_CURRENT_DESKTOP", "")

	methods := map[string]string{"SelectSources": "SelectDevices"}
	if err := cast.bus.ExportWithMap(cast, methods, path, "org.freedesktop.portal.RemoteDesktop"); err != nil {
		t.Fatal(err)
	}

	return cast.bus
}

func sharedConnections(t *testing.T, count func() [2]int) [2]int {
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

	return count()
}

func TestPortalRelease(t *testing.T) {
	session := remoteBus(t)

	system, err := dbus.Connect("unix:path=/run/dbus/system_bus_socket")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = system.Close() })

	count := func() [2]int { return [2]int{connections(t, session), connections(t, system)} }
	before := count()

	opened := sharedConnections(t, count)
	if opened != [2]int{before[0] + 1, before[1] + 1} {
		t.Fatal("画面と入力の接続がそれぞれのD-Busで開きませんでした", before, opened)
	}

	deadline := time.Now().Add(time.Second)
	for after := count(); after != before; after = count() {
		if time.Now().After(deadline) {
			t.Fatalf("切断後もD-Bus接続が残りました。開始前 %v、共有中 %v、終了後 %v", before, opened, after)
		}

		time.Sleep(time.Millisecond)
	}

	t.Logf("セッションバスとシステムバスの接続数は開始前 %v、共有中 %v、終了後 %v", before, opened, count())
}
