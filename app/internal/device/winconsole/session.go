package winconsole

type desktopScope struct {
	station string
	thread  string
	input   string
}

func (scope desktopScope) interactive() bool {
	return scope.station == "WinSta0" && scope.thread == "Default" && scope.input == "Default"
}

func sameConsole(process, active uint32) bool {
	// 切替中はコンソールのセッションIDが 0xffffffff になる。
	return active != 0xffffffff && process == active
}
