//go:build windows && amd64

package input

import (
	"context"
	"image"
	"os"
	"runtime"
	"unicode/utf8"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
	"golang.org/x/sys/windows"
)

// ApplyPhysicalSignIn は Windows の物理サインイン画面に単発の操作を渡す。
// display は取得プロセスが実際に配信した画面を使用する。
func ApplyPhysicalSignIn(ctx context.Context, display capture.Display, action signininput.Action) error {
	if !action.Valid() || display.Bounds.Empty() {
		return os.ErrInvalid
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	active := func() bool {
		stop, _, _ := keyState.Call(windows.VK_F12)
		return ctx.Err() == nil && stop&0x8000 == 0 && winconsole.OnPhysicalSignInDesktop()
	}
	if !active() || !managerModifiersReleased() {
		return os.ErrPermission
	}
	if action.Point != nil {
		layout := capture.Layout{display}
		if !applySignInPointer(layout, action, active) {
			return os.ErrPermission
		}
		return nil
	}
	if action.Kind == "text" {
		character, _ := utf8.DecodeRuneInString(action.Text)
		if !sendUnicodeStroke(character, active) {
			return os.ErrPermission
		}
		return nil
	}
	if !sendKeyStroke(lookup(action.Code), active) {
		return os.ErrPermission
	}
	return nil
}

func applySignInPointer(layout capture.Layout, action signininput.Action, active func() bool) bool {
	point, ok := layout.Point(0, image.Pt(int(*action.Point.X), int(*action.Point.Y)))
	if !ok || !active() {
		return false
	}
	if moved, _, _ := cursor.Call(uintptr(point.X), uintptr(point.Y)); moved == 0 {
		return false
	}
	if action.Kind == "move" {
		return true
	}
	var position struct{ X, Y int32 }
	if present, _, _ := physicalCursor.Call(uintptr(unsafe.Pointer(&position))); present == 0 || image.Pt(int(position.X), int(position.Y)) != point {
		return false
	}
	return sendInputBatch([]packet{
		{fields: [4]uint32{0, 0, 0, leftDown}},
		{fields: [4]uint32{0, 0, 0, leftDown * upFactor}},
	}, active)
}
