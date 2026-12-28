//go:build windows && amd64

package input

import (
	"errors"
	"image"
	"os"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

func TestConsentApproval(t *testing.T) {
	action := signininput.Action{Kind: "key", Code: "Enter"}

	bounds := image.Rect(0, 0, 640, 480)
	if err := (ConsentInput{Desktop: &winconsole.ConsentDesktop{}, Shown: bounds}).Apply(t.Context(), action); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("input was accepted without an approval callback", err)
	}

	if err := (ConsentInput{Desktop: &winconsole.ConsentDesktop{}, Shown: bounds, Approved: func() bool { return false }}).Apply(t.Context(), action); !errors.Is(err, os.ErrPermission) {
		t.Fatal("input was accepted after approval was withdrawn", err)
	}
}

func TestPointerScope(t *testing.T) {
	bounds := image.Rect(-640, -480, 0, 0)
	var x, y int32 = 65535, 65535
	action := signininput.Action{Kind: "click", Point: &signininput.Point{X: &x, Y: &y}}

	checked := false
	if (secureScope{bounds: bounds, allowed: func() bool { return true }, hit: func(point image.Point) bool {
		checked = point == image.Pt(-1, -1)

		return false
	}}).pointer(action) || !checked {
		t.Fatal("a point outside the matching window was not rejected before moving")
	}
}
