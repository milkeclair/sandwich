package winconsole

func sameConsole(process, active uint32) bool {
	// 切替中はコンソールのセッションIDが 0xffffffff になる。
	return active != 0xffffffff && process == active
}
