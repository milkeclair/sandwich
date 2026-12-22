//go:build linux && !android && cgo

package input

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestGrantUser(t *testing.T) {
	props := desktopProperties()
	if !canGrant(props, "1", 1000) {
		t.Fatal("通常画面で復旧許可を変更できません")
	}
}

func TestGrantGreeter(t *testing.T) {
	props := desktopProperties()
	props["Class"] = dbus.MakeVariant("greeter")
	if canGrant(props, "1", 1000) {
		t.Fatal("ログイン画面で復旧許可を変更できました")
	}
}

func TestGrantMissingClass(t *testing.T) {
	props := desktopProperties()
	delete(props, "Class")
	if canGrant(props, "1", 1000) {
		t.Fatal("セッション種別を確認せずに変更できました")
	}
}

func TestGrantLocked(t *testing.T) {
	props := desktopProperties()
	props["LockedHint"] = dbus.MakeVariant(true)
	if canGrant(props, "1", 1000) {
		t.Fatal("ロック中に復旧許可を変更できました")
	}
}

func TestGrantRemote(t *testing.T) {
	props := desktopProperties()
	props["Remote"] = dbus.MakeVariant(true)
	if canGrant(props, "1", 1000) {
		t.Fatal("遠隔セッションで復旧許可を変更できました")
	}
}

func TestGrantUnseated(t *testing.T) {
	props := desktopProperties()
	props["Seat"] = dbus.MakeVariant([]any{"", dbus.ObjectPath("/")})
	if canGrant(props, "1", 1000) {
		t.Fatal("座席のないセッションで復旧許可を変更できました")
	}
}
