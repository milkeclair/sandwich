//go:build windows && amd64

package standby

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

func TestPhysicalStandbyRequiresUnchangedSignedOutConsole(t *testing.T) {
	if err := physicalSignInState(3, 3, false, true); err != nil {
		t.Fatal("サインイン待ちの物理コンソールを拒否した", err)
	}

	if err := physicalSignInState(3, 3, true, true); !errors.Is(err, rdphost.ErrSignedIn) {
		t.Fatal("サインイン完了を検出できなかった", err)
	}

	for _, err := range []error{
		physicalSignInState(3, 4, false, true),
		physicalSignInState(3, 3, false, false),
		physicalSignInState(0, 0, false, true),
		physicalSignInState(^uint32(0), ^uint32(0), false, true),
	} {
		if !errors.Is(err, errSwitching) {
			t.Fatal("確認できない物理コンソールで受付できた", err)
		}
	}
}
