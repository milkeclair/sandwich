//go:build windows && amd64

package winconsole

type desktopScope struct {
	station string
	thread  string
	input   string
}

func (scope desktopScope) onDesktop(name string) bool {
	return scope.station == "WinSta0" && scope.thread == name && scope.input == name
}

func sameConsole(process, active uint32) bool {
	return attachedConsole(active) && process == active
}

func attachedConsole(active uint32) bool {
	// 切替中はコンソールのセッションIDが 0xffffffff になる。
	return active != 0 && active != 0xffffffff
}

func sessionUserState(name []uint16) (present, known bool) {
	if len(name) == 0 || name[len(name)-1] != 0 {
		return false, false
	}

	if name[0] != 0 {
		return true, true
	}

	return false, len(name) == 1
}
