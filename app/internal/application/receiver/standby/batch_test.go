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
