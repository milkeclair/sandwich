//go:build windows && amd64

package standby

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

func TestStandbyConsole(t *testing.T) {
	if err := consoleLoginState(consoleSnapshot{id: 3, present: false, known: true}, 3); err != nil {
		t.Fatal("サインイン待ちの物理コンソールを拒否した", err)
	}

	if err := consoleLoginState(consoleSnapshot{id: 3, present: true, known: true}, 3); !errors.Is(err, rdphost.ErrSignedIn) {
		t.Fatal("サインイン完了を検出できなかった", err)
	}

	for _, err := range []error{
		consoleLoginState(consoleSnapshot{id: 3, present: false, known: true}, 4),
		consoleLoginState(consoleSnapshot{id: 3, present: false, known: false}, 3),
		consoleLoginState(consoleSnapshot{id: 0, present: false, known: true}, 0),
		consoleLoginState(consoleSnapshot{id: ^uint32(0), present: false, known: true}, ^uint32(0)),
	} {
		if !errors.Is(err, errSwitching) {
			t.Fatal("確認できない物理コンソールで受付できた", err)
		}
	}
}
