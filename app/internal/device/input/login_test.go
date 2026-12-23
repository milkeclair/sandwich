//go:build linux && !android && cgo

package input

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func localLogin() login {
	var current login
	current.ID = "1"
	current.Kind = "wayland"
	current.User = 1000
	current.Active = true

	return current
}

func TestActiveLogin(t *testing.T) {
	if !localLogin().matches("1", 1000) {
		t.Fatal("同じセッションで操作できない")
	}
}

func TestLockedLogin(t *testing.T) {
	current := localLogin()

	current.Locked = true
	if current.matches("1", 1000) {
		t.Fatal("ロック中も操作できる")
	}
}

func TestOtherLogin(t *testing.T) {
	if localLogin().matches("2", 1000) {
		t.Fatal("別セッションを使用した")
	}
}

func TestOtherUser(t *testing.T) {
	if localLogin().matches("1", 1001) {
		t.Fatal("別ユーザーで操作できる")
	}
}

func TestRemoteLogin(t *testing.T) {
	current := localLogin()

	current.Remote = true
	if current.matches("1", 1000) {
		t.Fatal("遠隔セッションで操作できる")
	}
}

func TestInactiveLogin(t *testing.T) {
	current := localLogin()

	current.Active = false
	if current.matches("1", 1000) {
		t.Fatal("非アクティブなセッションを使用した")
	}
}

func desktopProperties() attributes {
	return map[string]dbus.Variant{
		"User":  dbus.MakeVariant([]any{uint32(1000), dbus.ObjectPath("/org/freedesktop/login1/user/_1000")}),
		"Class": dbus.MakeVariant("user"),
		"State": dbus.MakeVariant("active"),
		"Seat":  dbus.MakeVariant([]any{"seat0", dbus.ObjectPath("/org/freedesktop/login1/seat/seat0")}),
		"Id":    dbus.MakeVariant("1"), "Type": dbus.MakeVariant("wayland"),
		"Active": dbus.MakeVariant(true), "LockedHint": dbus.MakeVariant(false), "Remote": dbus.MakeVariant(false),
	}
}

func TestDesktopProperties(t *testing.T) {
	if !desktopProperties().authorized("1", 1000) {
		t.Fatal("logindのセッションを認識できない")
	}
}

func TestMissingLock(t *testing.T) {
	props := desktopProperties()
	delete(props, "LockedHint")

	if props.authorized("1", 1000) {
		t.Fatal("ロック状態が不明")
	}
}

func TestDesktopGreeter(t *testing.T) {
	props := desktopProperties()

	props["Class"] = dbus.MakeVariant("greeter")
	if props.authorized("1", 1000) {
		t.Fatal("ログイン画面を通常の共有先と判定しました")
	}
}

func TestDesktopUnknown(t *testing.T) {
	props := desktopProperties()
	delete(props, "Class")

	if props.authorized("1", 1000) {
		t.Fatal("種別不明の画面を通常の共有先と判定しました")
	}
}

func TestDesktopLockScreen(t *testing.T) {
	props := desktopProperties()

	props["Class"] = dbus.MakeVariant("lock-screen")
	if props.authorized("1", 1000) {
		t.Fatal("ロック画面を通常の共有先と判定しました")
	}
}

func TestDesktopUnseated(t *testing.T) {
	props := desktopProperties()

	props["Seat"] = dbus.MakeVariant([]any{"", dbus.ObjectPath("/")})
	if props.authorized("1", 1000) {
		t.Fatal("現地の画面に紐づかないセッションを許可しました")
	}
}

func TestDesktopMissingSeat(t *testing.T) {
	props := desktopProperties()
	delete(props, "Seat")

	if props.authorized("1", 1000) {
		t.Fatal("座席を確認せずに許可しました")
	}
}

func TestDesktopClosing(t *testing.T) {
	props := desktopProperties()

	props["State"] = dbus.MakeVariant("closing")
	if props.authorized("1", 1000) {
		t.Fatal("終了中のセッションを許可しました")
	}
}

func TestDesktopInvalidSeat(t *testing.T) {
	props := desktopProperties()

	props["Seat"] = dbus.MakeVariant([]any{"seat0", dbus.ObjectPath("/")})
	if props.authorized("1", 1000) {
		t.Fatal("座席の参照先がありません")
	}
}
