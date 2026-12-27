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
)

// ApplyPhysicalSignIn は Windows の物理サインイン画面に単発の操作を渡す。
// display は取得プロセスが実際に配信した画面を使用する。
func ApplyPhysicalSignIn(ctx context.Context, display capture.Display, action signininput.Action) error {
	return applySecureDesktopAction(ctx, display.Bounds, action, winconsole.OnPhysicalSignInDesktop, nil)
}

// ApplyPhysicalConsent forwards one user action to the same consent window shown to the viewer.
// approved must check the current explicit consent-viewing grant, not a pre-login recovery grant.
func ApplyPhysicalConsent(ctx context.Context, scope *winconsole.ConsentDesktop, shown image.Rectangle, action signininput.Action, approved func() bool) error {
	if scope == nil || approved == nil {
		return os.ErrInvalid
	}

	return applySecureDesktopAction(ctx, shown, action, func() bool {
		if !approved() {
			return false
		}

		bounds, ok := scope.Bounds()

		return ok && bounds == shown
	}, scope.HitTest)
}

func applySecureDesktopAction(ctx context.Context, bounds image.Rectangle, action signininput.Action, permitted func() bool, hit func(image.Point) bool) error {
	if !action.Valid() || bounds.Empty() {
		return os.ErrInvalid
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	stopped := false
	active := func() bool {
		if winconsole.PhysicalStopRequested() {
			stopped = true

			return false
		}

		return ctx.Err() == nil && permitted() && ctx.Err() == nil
	}

	err := sendSecureDesktopAction(bounds, action, active, hit)

	if stopped {
		return capture.ErrLocalStop
	}

	return err
}

func sendSecureDesktopAction(bounds image.Rectangle, action signininput.Action, active func() bool, hit func(image.Point) bool) error {
	if !active() || !managerModifiersReleased() {
		return os.ErrPermission
	}

	if action.Point != nil {
		layout := capture.Layout{{Bounds: bounds}}
		if !applySecurePointer(layout, action, active, hit) {
			return os.ErrPermission
		}

		return nil
	}

	return applySecureKey(action, active)
}

func applySecureKey(action signininput.Action, active func() bool) error {
	if action.Kind == textAction {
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

func applySecurePointer(layout capture.Layout, action signininput.Action, active func() bool, hit func(image.Point) bool) bool {
	point, ok := layout.Point(0, image.Pt(int(*action.Point.X), int(*action.Point.Y)))

	allowed := func() bool { return active() && (hit == nil || hit(point) && active()) }
	if !ok || !allowed() {
		return false
	}

	if moved, _, _ := cursor.Call(uintptr(point.X), uintptr(point.Y)); moved == 0 {
		return false
	}

	if action.Kind == moveEvent {
		return true
	}

	return sendInputBatch([]packet{
		{fields: [4]uint32{0, 0, 0, leftDown}},
		{fields: [4]uint32{0, 0, 0, leftDown * upFactor}},
	}, func() bool {
		if !allowed() {
			return false
		}

		var position struct{ X, Y int32 }
		present, _, _ := physicalCursor.Call(uintptr(unsafe.Pointer(&position)))

		return present != 0 && image.Pt(int(position.X), int(position.Y)) == point
	})
}
