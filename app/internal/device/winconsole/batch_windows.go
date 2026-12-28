package winconsole

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// IsReceiverBatchToken は復旧受付用の通常権限のバッチログオンを確認する。
func IsReceiverBatchToken(token windows.Token) bool {
	var elevated, size uint32
	const length = uint32(unsafe.Sizeof(elevated))
	// IsElevated は照会失敗でも false になるため、結果の取得自体も確認する。
	err := windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), length, &size)
	if err != nil || size != length || elevated != 0 {
		return false
	}

	groups, err := token.GetTokenGroups()

	return err == nil && groups != nil && hasBatchGroup(groups.AllGroups())
}

func hasBatchGroup(groups []windows.SIDAndAttributes) bool {
	for _, group := range groups {
		if group.Sid != nil && group.Attributes&windows.SE_GROUP_ENABLED != 0 && group.Sid.IsWellKnown(windows.WinBatchSid) {
			return true
		}
	}

	return false
}
