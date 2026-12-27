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
	// 切替中はコンソールのセッションIDが 0xffffffff になる。
	return active != 0 && active != 0xffffffff && process == active
}
