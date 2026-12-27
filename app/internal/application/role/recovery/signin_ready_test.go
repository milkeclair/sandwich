package recovery

import (
	"context"
	"io"
	"os"
	"testing"
	"testing/synctest"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestWaitForPhysicalLogonAllowsOnlyUnlockedOriginalSession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0

		ok := waitForPhysicalLogon(t.Context(), io.EOF, func() (bool, bool) {
			checks++

			return true, checks == 2
		})
		if !ok || checks != 2 {
			t.Fatal("ロック解除を待たずに完了を判定した")
		}
	})
}

func TestWaitForPhysicalLogonRejectsChangedSessionAndLocalStop(t *testing.T) {
	if waitForPhysicalLogon(t.Context(), io.EOF, func() (bool, bool) { return false, true }) {
		t.Fatal("変更されたコンソールで引き継ぎを開始した")
	}

	for _, err := range []error{capture.ErrLocalStop, os.ErrInvalid, nil} {
		if waitForPhysicalLogon(t.Context(), err, func() (bool, bool) { return true, true }) {
			t.Fatalf("正常な終了を示さない結果で復帰した: %v", err)
		}
	}
}

func TestWaitForPhysicalLogonStopsWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if waitForPhysicalLogon(t.Context(), io.EOF, func() (bool, bool) { return true, false }) {
			t.Fatal("期限内に解除されなかったセッションで復帰した")
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if waitForPhysicalLogon(ctx, io.EOF, func() (bool, bool) { return true, true }) {
			t.Fatal("切断後に復帰した")
		}
	})
}
