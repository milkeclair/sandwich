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
