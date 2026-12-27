//go:build windows && amd64

package signinagent

import (
	"context"
	"errors"
	"os"
	"testing"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func TestConsentLaunchWithoutExplicitApprovalFails(t *testing.T) {
	logon := winconsole.PhysicalLogon{Session: 7, Started: 100}
	if stream, err := LaunchConsentCapture(t.Context(), logon, nil); stream != nil || !errors.Is(err, os.ErrPermission) {
		t.Fatal("確認画面の取得を許可のない要求で起動できた", err)
	}
}

func TestLaunchCaptureChecksCanceledRequestFirst(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if stream, err := LaunchCapture(ctx); stream != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("取り消し済みの要求を起動前に拒否しなかった", err)
	}
}

func TestCaptureJobEndsWhenSupervisorHandleCloses(t *testing.T) {
	job, err := newCaptureJob()
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = windows.CloseHandle(job) }()

	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	if err := windows.QueryInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)), nil); err != nil {
		t.Fatal(err)
	}

	if limits.BasicLimitInformation.LimitFlags&windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE == 0 {
		t.Fatal("監督サービスがハンドルを閉じた後も取得が継続する設定になっている")
	}
}
