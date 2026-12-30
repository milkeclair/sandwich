//go:build linux && !android && cgo

package portal

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"
)

const ownerName = ":1.17"

func pressed(handle dbus.ObjectPath) *dbus.Signal {
	return &dbus.Signal{Path: root, Sender: ownerName, Name: shortcuts + "Activated", Body: []any{handle, stopAction, uint64(1), options{}}}
}

func shortcutSession() *Session {
	return &Session{handle: root + "/session/host", events: make(chan *dbus.Signal, 1)}
}

func TestRegisteredStop(t *testing.T) {
	if !bound(dbus.MakeVariant([]shortcut{{ID: stopAction, Properties: options{}}})) {
		t.Fatal("停止キーを認識できない")
	}
}

func TestDeniedStop(t *testing.T) {
	if bound(dbus.MakeVariant([]shortcut{})) {
		t.Fatal("未登録の停止キーを有効にした")
	}
}

func TestActivated(t *testing.T) {
	session := shortcutSession()
	session.events <- pressed(session.handle)

	if !session.activated(t.Context(), ownerName) {
		t.Fatal("停止操作を受け取れない")
	}
}

func TestOtherShortcutSession(t *testing.T) {
	session := shortcutSession()
	session.events <- pressed(root + "/session/previous")
	close(session.events)

	if session.activated(t.Context(), ownerName) {
		t.Fatal("前の共有のキーが届いた")
	}
}

func TestOtherSender(t *testing.T) {
	session := shortcutSession()
	session.events <- pressed(session.handle)
	close(session.events)

	if session.activated(t.Context(), ":1.42") {
		t.Fatal("ポータル以外から操作できた")
	}
}

func TestOtherAction(t *testing.T) {
	session := shortcutSession()
	event := pressed(session.handle)
	event.Body[1] = "another"
	session.events <- event
	close(session.events)

	if session.activated(t.Context(), ownerName) {
		t.Fatal("別のショートカットで停止した")
	}
}

func TestEndShortcut(t *testing.T) {
	session := shortcutSession()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if session.activated(ctx, ownerName) {
		t.Fatal("終了後にキーを処理した")
	}
}
