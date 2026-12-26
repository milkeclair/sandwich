//go:build linux && !android && cgo

package input

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func watchedSession() sessionWatch {
	return sessionWatch{id: "1", path: "/org/freedesktop/login1/session/_31", changes: make(chan *dbus.Signal, 2)}
}

func (w *sessionWatch) notify(changed attributes, invalid []string) {
	w.changes <- &dbus.Signal{Name: changedSignal, Path: w.path, Body: []any{sessionInterface, map[string]dbus.Variant(changed), invalid}}
}

func TestReturnToSession(t *testing.T) {
	watch := watchedSession()
	watch.notify(attributes{"Active": dbus.MakeVariant(false)}, nil)
	watch.notify(attributes{"Active": dbus.MakeVariant(true)}, nil)

	if watch.current() {
		t.Fatal("元の画面に戻ると以前の入力が有効になりました")
	}
}

func TestUnlockSession(t *testing.T) {
	watch := watchedSession()
	watch.notify(attributes{"LockedHint": dbus.MakeVariant(true)}, nil)
	watch.notify(attributes{"LockedHint": dbus.MakeVariant(false)}, nil)

	if watch.current() {
		t.Fatal("ロック解除後に以前の入力が有効になりました")
	}
}

func TestUnknownSessionState(t *testing.T) {
	watch := watchedSession()
	watch.notify(nil, []string{"State"})

	if watch.current() {
		t.Fatal("状態が不明なセッションで入力が有効です")
	}
}

func TestUnrelatedChange(t *testing.T) {
	watch := watchedSession()
	watch.notify(attributes{"IdleHint": dbus.MakeVariant(true)}, nil)

	if !watch.current() {
		t.Fatal("アイドル状態の通知で接続を終了しました")
	}
}

func TestSessionBusClosed(t *testing.T) {
	watch := watchedSession()
	close(watch.changes)

	if watch.current() {
		t.Fatal("セッション監視の終了後も入力が有効です")
	}
}

func TestSessionRemainsClosed(t *testing.T) {
	watch := watchedSession()
	watch.notify(attributes{"Active": dbus.MakeVariant(false)}, nil)
	watch.current()
	watch.notify(attributes{"Active": dbus.MakeVariant(true)}, nil)

	if watch.current() {
		t.Fatal("前面に戻った通知で終了済みの操作が再開しました")
	}
}

func TestOtherSessionChange(t *testing.T) {
	watch := watchedSession()
	watch.changes <- &dbus.Signal{Path: "/org/freedesktop/login1/session/_32", Name: changedSignal}

	if !watch.current() {
		t.Fatal("別の画面の状態変更で操作が止まりました")
	}
}

func (w *sessionWatch) removeSession(id string, path dbus.ObjectPath) {
	w.changes <- &dbus.Signal{
		Path: "/org/freedesktop/login1",
		Name: "org.freedesktop.login1.Manager.SessionRemoved",
		Body: []any{id, path},
	}
}

func TestSessionRemoval(t *testing.T) {
	watch := watchedSession()
	watch.removeSession(watch.id, watch.path)

	if watch.current() {
		t.Fatal("終了したセッションの入力が有効です")
	}
}

func TestOtherRemoval(t *testing.T) {
	watch := watchedSession()
	watch.removeSession("2", "/org/freedesktop/login1/session/_32")

	if !watch.current() {
		t.Fatal("別セッションの終了で操作が止まりました")
	}
}

func TestInvalidRemoval(t *testing.T) {
	watch := watchedSession()
	watch.changes <- &dbus.Signal{
		Path: "/org/freedesktop/login1",
		Name: "org.freedesktop.login1.Manager.SessionRemoved",
	}

	if watch.current() {
		t.Fatal("終了したセッションを識別できないまま入力が有効です")
	}
}

func TestLoginReplacement(t *testing.T) {
	watch := watchedSession()
	watch.changes <- &dbus.Signal{
		Path: "/org/freedesktop/DBus",
		Name: "org.freedesktop.DBus.NameOwnerChanged",
		Body: []any{loginService, ":1.12", ":1.13"},
	}

	if watch.current() {
		t.Fatal("ログイン管理の交代をまたいで古い入力が有効です")
	}
}

func TestLoginRestart(t *testing.T) {
	watch := watchedSession()
	watch.changes <- &dbus.Signal{
		Path: "/org/freedesktop/DBus",
		Name: "org.freedesktop.DBus.NameOwnerChanged",
		Body: []any{loginService, ":1.12", ""},
	}
	watch.changes <- &dbus.Signal{
		Path: "/org/freedesktop/DBus",
		Name: "org.freedesktop.DBus.NameOwnerChanged",
		Body: []any{loginService, "", ":1.13"},
	}

	if watch.current() {
		t.Fatal("同じ画面が復元されたときに古い操作を再開しました")
	}
}

func TestOtherService(t *testing.T) {
	watch := watchedSession()
	watch.changes <- &dbus.Signal{
		Path: busPath,
		Name: busService + ".NameOwnerChanged",
		Body: []any{"org.example.Other", ":1.12", ":1.13"},
	}

	if !watch.current() {
		t.Fatal("別のサービスが交代して操作が止まりました")
	}
}

func TestUnknownOwnerChange(t *testing.T) {
	watch := watchedSession()
	watch.changes <- &dbus.Signal{Path: busPath, Name: busService + ".NameOwnerChanged"}

	if watch.current() {
		t.Fatal("交代したサービスが不明なまま以前の操作が有効です")
	}
}
