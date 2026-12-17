//go:build linux && !android && cgo && integration

package portal

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestMissingPortal(t *testing.T) {
	if s := Open(t.Context()); s != nil {
		s.Close()
		t.Fatal("許可なしで共有を開始")
	}
}

func TestRevoked(t *testing.T) {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	s := Session{bus: bus, handle: root + "/session/test", events: make(chan *dbus.Signal, 1)}
	s.events <- &dbus.Signal{Name: "org.freedesktop.portal.Session.Closed", Path: s.handle}
	if s.Active() {
		t.Fatal("取り消された共有が有効")
	}
}

func TestOtherSession(t *testing.T) {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	s := Session{bus: bus, handle: root + "/session/test", events: make(chan *dbus.Signal, 1)}
	s.events <- &dbus.Signal{Name: "org.freedesktop.portal.Session.Closed", Path: root + "/session/other"}
	if !s.Active() {
		t.Fatal("別の共有の終了で停止")
	}
}
