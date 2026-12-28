//go:build windows && amd64

package winconsole

import (
	"os"

	"golang.org/x/sys/windows"
)

// ProcessStartTime は PID を再利用した別プロセスを区別するための Windows の作成時刻。
func ProcessStartTime(process windows.Handle) (uint64, error) {
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(process, &created, &exited, &kernel, &user); err != nil {
		return 0, err
	}

	return uint64(created.HighDateTime)<<32 | uint64(created.LowDateTime), nil
}

// OpenLauncher は作成時刻を照合し、呼び出し側に起動元のプロセスハンドルを渡す。
// 実行ファイル、セッション、パイプの相手は呼び出し側が別途照合する。
func OpenLauncher(launch PipeLaunch) (windows.Handle, error) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, launch.PID)
	if err != nil {
		return 0, err
	}

	started, err := ProcessStartTime(process)
	if err != nil || started != launch.Started || !processAlive(process) {
		_ = windows.CloseHandle(process)

		return 0, os.ErrPermission
	}

	return process, nil
}
