//go:build windows

package standby

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func group(t *testing.T, kind windows.WELL_KNOWN_SID_TYPE) windows.SIDAndAttributes {
	t.Helper()

	sid, err := windows.CreateWellKnownSid(kind)
	if err != nil {
		t.Fatal(err)
	}

	return windows.SIDAndAttributes{Sid: sid, Attributes: windows.SE_GROUP_ENABLED}
}

func TestScheduled(t *testing.T) {
	if !scheduled([]windows.SIDAndAttributes{group(t, windows.WinWorldSid), group(t, windows.WinBatchSid)}) {
		t.Fatal("バッチ実行を識別できません")
	}
}

func TestInteractive(t *testing.T) {
	if scheduled([]windows.SIDAndAttributes{group(t, windows.WinInteractiveSid)}) {
		t.Fatal("通常の操作画面で復旧受付を開始できます")
	}
}

func TestInactiveBatch(t *testing.T) {
	batchGroup := group(t, windows.WinBatchSid)

	batchGroup.Attributes = windows.SE_GROUP_USE_FOR_DENY_ONLY
	if scheduled([]windows.SIDAndAttributes{batchGroup}) {
		t.Fatal("拒否専用のグループで受付を開始できます")
	}
}

func TestLocalProcess(t *testing.T) {
	interactive, err := windows.Token(0).IsMember(group(t, windows.WinInteractiveSid).Sid)
	if err != nil {
		t.Fatal(err)
	}

	if !interactive {
		t.Skip("対話ログオン中のWindowsで検査してください")
	}

	dir := t.TempDir()
	t.Setenv("AppData", dir)

	file := filepath.Join(dir, "endpoint")
	if err := Run(t.Context(), file, origin); !errors.Is(err, os.ErrPermission) {
		t.Fatal("通常の起動で復旧受付を拒否しませんでした", err)
	}
}
