//go:build linux && !android

package systemd

import (
	"bytes"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestSameInstance(t *testing.T) {
	id := bytes.Repeat([]byte{1}, 16)

	unit := instance{invocation: id}
	if !unit.current(dbus.MakeVariant(id)) {
		t.Fatal("同じ起動の主プロセスを拒否しました")
	}
}

func TestPreviousInstance(t *testing.T) {
	unit := instance{invocation: bytes.Repeat([]byte{1}, 16)}
	if unit.current(dbus.MakeVariant(bytes.Repeat([]byte{2}, 16))) {
		t.Fatal("プロセス番号が一致しただけで前の起動を許可しました")
	}
}

func TestMainProcess(t *testing.T) {
	live := running{main: dbus.MakeVariant(uint32(73)), owner: dbus.MakeVariant(uint32(100))}
	if !live.matches(Process{PID: 73, UID: 100}) {
		t.Fatal("登録サービスの実行ユーザーと主プロセスを照合できません")
	}
}

func TestOtherProcess(t *testing.T) {
	live := running{main: dbus.MakeVariant(uint32(74)), owner: dbus.MakeVariant(uint32(100))}
	if live.matches(Process{PID: 73, UID: 100}) {
		t.Fatal("主プロセス以外からの応答を許可しました")
	}
}

func TestDifferentOwner(t *testing.T) {
	live := running{main: dbus.MakeVariant(uint32(73)), owner: dbus.MakeVariant(uint32(101))}
	if live.matches(Process{PID: 73, UID: 100}) {
		t.Fatal("実行ユーザーが異なる応答を受け入れました")
	}
}

func TestUnknownOwner(t *testing.T) {
	live := running{main: dbus.MakeVariant(uint32(73))}
	if live.matches(Process{PID: 73, UID: 100}) {
		t.Fatal("実行ユーザーを確認できない応答を受け入れました")
	}
}

func TestRootService(t *testing.T) {
	live := running{main: dbus.MakeVariant(uint32(73)), owner: dbus.MakeVariant(uint32(0))}
	if live.matches(Process{PID: 73, UID: 0}) {
		t.Fatal("管理者で動作する登録サービスを許可しました")
	}
}

func TestEmptyInstance(t *testing.T) {
	id := make([]byte, 16)

	unit := instance{invocation: id}
	if unit.current(dbus.MakeVariant(id)) {
		t.Fatal("起動を識別できないサービスを許可しました")
	}
}
