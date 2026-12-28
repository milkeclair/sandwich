//go:build windows && amd64

package winconsole

import (
	"errors"
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

func TestOpenLauncherChecksProcessCreationTime(t *testing.T) {
	started, err := ProcessStartTime(windows.CurrentProcess())
	if err != nil {
		t.Fatal(err)
	}

	launch := PipeLaunch{PID: windows.GetCurrentProcessId(), Started: started}

	process, err := OpenLauncher(launch)
	if err != nil {
		t.Fatal("作成時刻が一致するプロセスを開けなかった", err)
	}

	_ = windows.CloseHandle(process)
	launch.Started++

	process, err = OpenLauncher(launch)
	if process != 0 || !errors.Is(err, os.ErrPermission) {
		if process != 0 {
			_ = windows.CloseHandle(process)
		}

		t.Fatal("PID が同じでも作成時刻の異なるプロセスを拒否しなかった", err)
	}
}
