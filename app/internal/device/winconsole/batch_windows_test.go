package winconsole

import (
	"testing"

	"golang.org/x/sys/windows"
)

func batchTestGroup(t *testing.T, kind windows.WELL_KNOWN_SID_TYPE) windows.SIDAndAttributes {
	t.Helper()

	sid, err := windows.CreateWellKnownSid(kind)
	if err != nil {
		t.Fatal(err)
	}

	return windows.SIDAndAttributes{Sid: sid, Attributes: windows.SE_GROUP_ENABLED}
}

func TestScheduled(t *testing.T) {
	if !hasBatchGroup([]windows.SIDAndAttributes{batchTestGroup(t, windows.WinWorldSid), batchTestGroup(t, windows.WinBatchSid)}) {
		t.Fatal("バッチ実行を識別できません")
	}
}

func TestInteractive(t *testing.T) {
	if hasBatchGroup([]windows.SIDAndAttributes{batchTestGroup(t, windows.WinInteractiveSid)}) {
		t.Fatal("通常の操作画面で復旧受付を開始できます")
	}
}

func TestInactiveBatch(t *testing.T) {
	batchGroup := batchTestGroup(t, windows.WinBatchSid)

	batchGroup.Attributes = windows.SE_GROUP_USE_FOR_DENY_ONLY
	if hasBatchGroup([]windows.SIDAndAttributes{batchGroup}) {
		t.Fatal("拒否専用のグループで受付を開始できます")
	}
}
