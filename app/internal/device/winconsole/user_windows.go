package winconsole

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var querySessionUser = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")

// SessionHasUser は名前をコピーせず、Windows の応答が空の名前かどうかだけを確認する。
// 照会に失敗した場合や応答が不正な場合は known を false にする。
func SessionHasUser(session uint32) (present, known bool) {
	const userName = 5 // WTSUserName
	var name *uint16
	var size uint32

	result, _, _ := querySessionUser.Call(0, uintptr(session), userName, uintptr(unsafe.Pointer(&name)), uintptr(unsafe.Pointer(&size)))
	if name != nil {
		defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(name)))
	}

	const unit = uint32(unsafe.Sizeof(*name))
	if result == 0 || name == nil || size < unit || size%unit != 0 {
		return false, false
	}

	return sessionUserState(unsafe.Slice(name, size/unit))
}

// IsPhysicalSignInSession は指定した現地セッションにユーザーがログオンしていないかを調べる。
// 前面の Winlogon デスクトップかどうかは取得プロセスが別途照合する。
func IsPhysicalSignInSession(session uint32) bool {
	return physicalConsoleUser(session, false)
}

// IsPhysicalConsoleUserSignedIn は同じ現地セッションにもユーザーがログオンしたかを調べる。
func IsPhysicalConsoleUserSignedIn(session uint32) bool {
	return physicalConsoleUser(session, true)
}

func physicalConsoleUser(session uint32, signedIn bool) bool {
	if !sameConsole(session, windows.WTSGetActiveConsoleSessionId()) {
		return false
	}

	present, known := SessionHasUser(session)

	return known && present == signedIn && session == windows.WTSGetActiveConsoleSessionId()
}
