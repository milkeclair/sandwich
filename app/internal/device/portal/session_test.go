//go:build linux && !android && cgo && integration

package portal

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func testBus(t *testing.T) *dbus.Conn {
	t.Helper()

	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := bus.Close(); err != nil {
			t.Error(err)
		}
	})

	return bus
}

func TestMissingPortal(t *testing.T) {
	s, reason := Open(t.Context(), Resume{})
	if s != nil {
		s.Close()
		t.Fatal("許可なしで共有を開始")
	}

	if reason != noSession {
		t.Fatal(reason)
	}
}

func TestRevoked(t *testing.T) {
	bus := testBus(t)
	s := Session{bus: bus, handle: root + "/session/test", events: make(chan *dbus.Signal, 1)}
	s.events <- &dbus.Signal{Name: "org.freedesktop.portal.Session.Closed", Path: s.handle}

	if s.Active() {
		t.Fatal("取り消された共有が有効")
	}
}

func TestOtherSession(t *testing.T) {
	bus := testBus(t)
	s := Session{bus: bus, handle: root + "/session/test", events: make(chan *dbus.Signal, 1)}
	s.events <- &dbus.Signal{Name: "org.freedesktop.portal.Session.Closed", Path: root + "/session/other"}

	if !s.Active() {
		t.Fatal("別の共有の終了で停止")
	}
}

func TestRevokedAdditionalOutput(t *testing.T) {
	main := &Session{bus: testBus(t), handle: root + "/session/primary", events: make(chan *dbus.Signal, 1)}
	other := &Session{bus: testBus(t), handle: root + "/session/other", events: make(chan *dbus.Signal, 1)}

	main.extra = append(main.extra, other)
	if !main.Active() {
		t.Fatal("両方の共有が有効な間に停止した")
	}

	other.events <- &dbus.Signal{Name: "org.freedesktop.portal.Session.Closed", Path: other.handle}

	if main.Active() {
		t.Fatal("追加画面への許可が取り消された後も操作できる")
	}
}

func TestMultiple(t *testing.T) {
	layout := displays(dbus.MakeVariant([]node{
		{ID: 17, Props: options{"size": dbus.MakeVariant(size{1920, 1080})}},
		{ID: 24, Props: options{"logical_size": dbus.MakeVariant(size{800, 600}), "size": dbus.MakeVariant(size{1600, 1200})}},
	}))
	if len(layout) != 2 || layout[1].ID != 24 || layout[1].Bounds.Dx() != 800 {
		t.Fatal(layout)
	}
}

func TestDuplicate(t *testing.T) {
	m := node{ID: 17, Props: options{"size": dbus.MakeVariant(size{1920, 1080})}}
	if displays(dbus.MakeVariant([]node{m, m})) != nil {
		t.Fatal("重複した画面を許可")
	}
}

func TestMissingSize(t *testing.T) {
	if displays(dbus.MakeVariant([]node{{ID: 4}})) != nil {
		t.Fatal("寸法なし")
	}
}

func TestPortalExit(t *testing.T) {
	bus := testBus(t)
	s := Session{bus: bus, events: make(chan *dbus.Signal, 1)}
	s.events <- &dbus.Signal{Name: "org.freedesktop.DBus.NameOwnerChanged"}

	if s.Active() {
		t.Fatal("ポータル終了後も共有状態が残った")
	}
}

func TestShortcutUnavailable(t *testing.T) {
	WatchStop(t.Context(), func() { t.Error("停止キー未登録で共有を停止した") })
}
