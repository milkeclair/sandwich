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
	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

// ApplyConsoleLogin は Windows の物理サインイン画面に単発の操作を渡す。
// display は取得プロセスが実際に配信した画面を使用する。
func ApplyConsoleLogin(ctx context.Context, display capture.Display, action signininput.Action) error {
	return (secureScope{bounds: display.Bounds, allowed: winconsole.OnLoginDesktop}).apply(ctx, action)
}

// ConsentInput binds input to the confirmation window already shown to the viewer.
type ConsentInput struct {
	Desktop  *winconsole.ConsentDesktop
	Shown    image.Rectangle
	Approved func() bool
}

// Apply forwards one user action to the same consent window shown to the viewer.
// approved must check the current explicit consent-viewing grant, not a pre-login recovery grant.
func (input ConsentInput) Apply(ctx context.Context, action signininput.Action) error {
	scope, shown, approved := input.Desktop, input.Shown, input.Approved
	if scope == nil || approved == nil {
		return os.ErrInvalid
	}

	return (secureScope{bounds: shown, hit: scope.HitTest, allowed: func() bool {
		if !approved() {
			return false
		}

		bounds, ok := scope.Bounds()

		return ok && bounds == shown
	}}).apply(ctx, action)
}

type secureScope struct {
	bounds  image.Rectangle
	allowed func() bool
	hit     func(image.Point) bool
}

func (scope secureScope) apply(ctx context.Context, action signininput.Action) error {
	if !action.Valid() || scope.bounds.Empty() {
		return os.ErrInvalid
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	stopped := false
	permitted := scope.allowed
	scope.allowed = func() bool {
		if winconsole.PhysicalStopRequested() {
			stopped = true

			return false
		}

		return ctx.Err() == nil && permitted() && ctx.Err() == nil
	}

	err := scope.send(action)

	if stopped {
		return capture.ErrLocalStop
	}

	return err
}

func (scope secureScope) send(action signininput.Action) error {
	if !scope.allowed() || !managerModifiersReleased() {
		return os.ErrPermission
	}

	if action.Point != nil {
		if !scope.pointer(action) {
			return os.ErrPermission
		}

		return nil
	}

	return applySecureKey(action, scope.allowed)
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

func (scope secureScope) pointer(action signininput.Action) bool {
	layout := capture.Layout{{Bounds: scope.bounds}}
	active, hit := scope.allowed, scope.hit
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
