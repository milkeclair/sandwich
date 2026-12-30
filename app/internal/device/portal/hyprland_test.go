//go:build linux && !android && cgo

package portal

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestHyprland(t *testing.T) {
	if !hyprland("Hyprland:wlroots") {
		t.Fatal("Hyprland未検出")
	}
}

func TestOtherDesktop(t *testing.T) {
	if hyprland("GNOME") {
		t.Fatal("別環境で仮想入力を選択")
	}
}

func TestSharedOutput(t *testing.T) {
	stream := dbus.MakeVariant([]node{{ID: 42, Props: options{"source_type": dbus.MakeVariant(uint32(1)), "mapping_id": dbus.MakeVariant("Virtual-1")}}})

	outputs, ok := monitorNames(stream)
	if !ok || outputs[42] != "Virtual-1" {
		t.Fatal(outputs)
	}
}

func TestWindowDenied(t *testing.T) {
	stream := dbus.MakeVariant([]node{{ID: 42, Props: options{"source_type": dbus.MakeVariant(uint32(2))}}})
	if _, ok := monitorNames(stream); ok {
		t.Fatal("ウィンドウのみの共有で入力が可能")
	}
}

func TestAmbiguousOutput(t *testing.T) {
	streams := dbus.MakeVariant([]node{
		{ID: 1, Props: options{"source_type": dbus.MakeVariant(uint32(1))}},
		{ID: 2, Props: options{"source_type": dbus.MakeVariant(uint32(1))}},
	})
	if _, ok := monitorNames(streams); ok {
		t.Fatal("出力を区別できない")
	}
}

func TestEmbeddedCursor(t *testing.T) {
	opts := options{}
	if !selectCursor(opts, dbus.MakeVariant(uint32(3))) || opts["cursor_mode"].Value() != uint32(2) {
		t.Fatal(opts)
	}
}

func TestNoEmbeddedCursor(t *testing.T) {
	opts := options{}
	if selectCursor(opts, dbus.MakeVariant(uint32(5))) || opts["cursor_mode"].Value() != nil {
		t.Fatal(opts)
	}
}

func TestCursorOnlyForSelectedOutput(t *testing.T) {
	selected := testOutput(10, "Virtual-1")
	const embedded = false
	const independent = true
	selected.setCursor(embedded, independent)

	if selected.layout[0].Portal.Cursor == nil || selected.layout[0].Portal.EmbeddedCursor {
		t.Fatal("位置の独立取得と映像埋め込みを排他にできない")
	}
}

func TestNoCursorWithoutGrant(t *testing.T) {
	selected := testOutput(10, "Virtual-1")
	selected.outputs = nil
	const embedded = false
	const independent = true
	selected.setCursor(embedded, independent)

	if selected.layout[0].Portal.Cursor != nil {
		t.Fatal("出力名のない画面を独立取得した")
	}
}
