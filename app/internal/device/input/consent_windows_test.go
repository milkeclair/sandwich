//go:build windows && amd64

package input

import (
	"errors"
	"image"
	"os"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

func TestPhysicalConsentInputRequiresApproval(t *testing.T) {
	action := signininput.Action{Kind: "key", Code: "Enter"}

	bounds := image.Rect(0, 0, 640, 480)
	if err := ApplyPhysicalConsent(t.Context(), &winconsole.ConsentDesktop{}, bounds, action, nil); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("input was accepted without an approval callback", err)
	}

	if err := ApplyPhysicalConsent(t.Context(), &winconsole.ConsentDesktop{}, bounds, action, func() bool { return false }); !errors.Is(err, os.ErrPermission) {
		t.Fatal("input was accepted after approval was withdrawn", err)
	}
}

func TestSecurePointerChecksWindowBeforeMoving(t *testing.T) {
	bounds := image.Rect(-640, -480, 0, 0)
	var x, y int32 = 65535, 65535
	action := signininput.Action{Kind: "click", Point: &signininput.Point{X: &x, Y: &y}}

	checked := false
	if applySecurePointer(capture.Layout{{Bounds: bounds}}, action, func() bool { return true }, func(point image.Point) bool {
		checked = point == image.Pt(-1, -1)

		return false
	}) || !checked {
		t.Fatal("a point outside the matching window was not rejected before moving")
	}
}
