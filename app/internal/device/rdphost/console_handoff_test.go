//go:build windows

package rdphost

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
)

func TestHandoffPair(t *testing.T) {
	for _, pair := range [][2]uint32{{0, 1}, {1, 0xffffffff}, {4, 4}, {0xffffffff, 1}} {
		if _, err := handoffSessions(pair[0], pair[1]); !errors.Is(err, ErrConsoleHandoff) {
			t.Fatalf("移行できない組を許可しました: %v", pair)
		}
	}
}

func TestHandoffConsole(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handoff := ConsoleHandoff{remote: 4, console: 2}

		var checks int

		err := handoff.await(t.Context(), func() uint32 {
			checks++
			if checks == 1 {
				return handoff.console
			}

			return handoff.remote
		})
		if err != nil || checks != 2 {
			t.Fatalf("元の Windows セッションがコンソールに付くまで待てません: checks=%d err=%v", checks, err)
		}
	})
}

func TestHandoffWrongSession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handoff := ConsoleHandoff{remote: 4, console: 2}

		err := handoff.await(t.Context(), func() uint32 { return 9 })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("別のユーザーセッションがコンソールに付いたときに移行が完了しました", err)
		}
	})
}
