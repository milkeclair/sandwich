//go:build linux && !android

package wayvnc

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func loginScreen() properties {
	return properties{
		"Id":      dbus.MakeVariant("1"),
		"Class":   dbus.MakeVariant("greeter"),
		"Service": dbus.MakeVariant("greetd-greeter"),
		"Active":  dbus.MakeVariant(true),
		"Remote":  dbus.MakeVariant(false),
		"State":   dbus.MakeVariant("active"),
		"Seat":    dbus.MakeVariant(reference{"seat0", "/seat"}),
		"User": dbus.MakeVariant(struct {
			UID  uint32
			Path dbus.ObjectPath
		}{100, "/user"}),
	}
}

func TestForeground(t *testing.T) {
	screen, ok := loginScreen().identify("/session", 100)
	if !ok || screen.session != (reference{"1", "/session"}) {
		t.Fatal("前面のログイン画面を識別できません")
	}
}

func TestOwnerMismatch(t *testing.T) {
	if _, ok := loginScreen().identify("/session", 101); ok {
		t.Fatal("別ユーザーの画面を許可しました")
	}
}

func TestDesktop(t *testing.T) {
	props := loginScreen()

	props["Class"] = dbus.MakeVariant("user")
	if _, ok := props.identify("/session", 100); ok {
		t.Fatal("通常画面をログイン画面と誤認しました")
	}
}

func TestOtherService(t *testing.T) {
	props := loginScreen()

	props["Service"] = dbus.MakeVariant("other")
	if _, ok := props.identify("/session", 100); ok {
		t.Fatal("対象外のログインサービスを許可しました")
	}
}

func TestBackground(t *testing.T) {
	props := loginScreen()

	props["Active"] = dbus.MakeVariant(false)
	if _, ok := props.identify("/session", 100); ok {
		t.Fatal("背面のログイン画面を許可しました")
	}
}

func TestUnknownOrigin(t *testing.T) {
	props := loginScreen()
	delete(props, "Remote")

	if _, ok := props.identify("/session", 100); ok {
		t.Fatal("現地であることを確認できない画面を許可しました")
	}
}

func TestMissingSeat(t *testing.T) {
	props := loginScreen()
	delete(props, "Seat")

	if _, ok := props.identify("/session", 100); ok {
		t.Fatal("座席のない画面を許可しました")
	}
}

func TestSeatSwitch(t *testing.T) {
	update := map[string]dbus.Variant{"ActiveSession": dbus.MakeVariant(reference{"2", "/other"})}

	signal := &dbus.Signal{Name: "org.freedesktop.DBus.Properties.PropertiesChanged", Body: []any{seatInterface, update, []string{}}}
	if !changed(signal) {
		t.Fatal("画面が変わっても接続を維持しました")
	}
}

func TestOtherLogin(t *testing.T) {
	update := map[string]dbus.Variant{"Sessions": dbus.MakeVariant([]reference{})}

	signal := &dbus.Signal{Name: "org.freedesktop.DBus.Properties.PropertiesChanged", Body: []any{seatInterface, update, []string{}}}
	if changed(signal) {
		t.Fatal("前面の画面が変わらずに接続を終了しました")
	}
}

func TestUnknownSeat(t *testing.T) {
	signal := &dbus.Signal{
		Name: "org.freedesktop.DBus.Properties.PropertiesChanged",
		Body: []any{seatInterface, map[string]dbus.Variant{}, []string{"ActiveSession"}},
	}

	if !changed(signal) {
		t.Fatal("前面を確認できなくなった接続を維持しました")
	}
}

func TestEndedSession(t *testing.T) {
	if !changed(&dbus.Signal{Name: loginService + ".Manager.SessionRemoved"}) {
		t.Fatal("終了したログイン画面への接続を維持しました")
	}
}

func TestLostService(t *testing.T) {
	if !changed(&dbus.Signal{Name: "org.freedesktop.DBus.NameOwnerChanged"}) {
		t.Fatal("監視サービスの交代後も接続を維持しました")
	}
}
