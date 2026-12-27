//go:build windows && amd64

package consoleagent

import "golang.org/x/sys/windows"

func startedAt(process windows.Handle) (uint64, error) {
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(process, &created, &exited, &kernel, &user); err != nil {
		return 0, err
	}

	return uint64(created.HighDateTime)<<32 | uint64(created.LowDateTime), nil
}
