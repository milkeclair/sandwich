package rdphost

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var querySession = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")

// WTSConnected はユーザーが存在しないことを保証しない。
// 名前を文字列にコピーせず、OSが返したバッファの中で空かどうかだけを見る。
func consoleUser(sessionID uint32) error {
	const userName = 5 // WTSUserName

	var (
		name *uint16
		size uint32
	)

	ok, _, _ := querySession.Call(0, uintptr(sessionID), userName, uintptr(unsafe.Pointer(&name)), uintptr(unsafe.Pointer(&size)))
	if ok == 0 || name == nil {
		return ErrUnavailable
	}

	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(name)))

	const unit = uint32(unsafe.Sizeof(*name))
	if size < unit || size%unit != 0 {
		return ErrUnavailable
	}

	return userState(unsafe.Slice(name, size/unit))
}

func userState(name []uint16) error {
	if len(name) == 0 || name[len(name)-1] != 0 {
		return ErrUnavailable
	}

	if name[0] != 0 {
		return ErrSignedIn
	}

	if len(name) != 1 {
		return ErrUnavailable
	}

	return nil
}
