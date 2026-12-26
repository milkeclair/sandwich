//go:build linux && !android

package standby

import (
	"errors"
	"os"
	"strconv"
	"testing"
)

func TestSeatRole(t *testing.T) {
	linuxDir(t)

	if err := CheckSeat(t.Context(), []string{"greeter", "receiver"}); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("画面と登録を兼ねる指定を許可しました", err)
	}
}

func TestSeatRoot(t *testing.T) {
	linuxDir(t)

	if err := CheckSeat(t.Context(), []string{"receiver", "0"}); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("特権ユーザーの画面を許可しました", err)
	}
}

func TestSeatOwner(t *testing.T) {
	linuxDir(t)
	uid := strconv.Itoa(os.Geteuid())

	if err := CheckSeat(t.Context(), []string{"receiver", uid}); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("画面と同一ユーザーの登録サービスを許可しました", err)
	}
}

func TestSeatProcess(t *testing.T) {
	linuxDir(t)
	t.Setenv("LISTEN_PID", "1")
	t.Setenv("LISTEN_FDS", "1")

	if _, err := seatConnection(t.Context()); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("別プロセスに渡された待受を使いました", err)
	}
}

func TestSeatRestart(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "1")

	if err := CheckSeat(t.Context(), []string{"greeter"}); !errors.Is(err, os.ErrPermission) {
		t.Fatal("更新中の起動で画面の照合を開始しました", err)
	}
}
