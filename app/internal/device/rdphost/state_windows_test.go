package rdphost

import (
	"errors"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestStartPending(t *testing.T) {
	active, err := serviceState(windows.SERVICE_STATUS{CurrentState: windows.SERVICE_START_PENDING, CheckPoint: 3, WaitHint: 2500})

	progress, ok := errors.AsType[*Starting](err)
	if active || !ok || progress.Checkpoint != 3 || progress.WaitHint != 2500*time.Millisecond {
		t.Fatal("Windowsの起動状況が一致しません", err)
	}
}

func TestStopPending(t *testing.T) {
	active, err := serviceState(windows.SERVICE_STATUS{CurrentState: windows.SERVICE_STOP_PENDING, WaitHint: 2500})
	if active || err != nil {
		t.Fatal("停止処理を起動中と判定しました", err)
	}
}
