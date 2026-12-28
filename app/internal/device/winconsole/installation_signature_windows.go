//go:build windows && amd64

package winconsole

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func verifyExecutable(image *ConsoleImage) error {
	path, err := windows.UTF16PtrFromString(image.path)
	if err != nil {
		return err
	}

	file := windows.WinTrustFileInfo{FilePath: path, File: image.file}
	file.Size = uint32(unsafe.Sizeof(file))
	trust := windows.WinTrustData{
		UIChoice: windows.WTD_UI_NONE, RevocationChecks: windows.WTD_REVOKE_WHOLECHAIN,
		UnionChoice: windows.WTD_CHOICE_FILE, StateAction: windows.WTD_STATEACTION_VERIFY,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&file),
		ProvFlags:                       windows.WTD_REVOCATION_CHECK_CHAIN_EXCLUDE_ROOT | windows.WTD_CACHE_ONLY_URL_RETRIEVAL,
	}
	trust.Size = uint32(unsafe.Sizeof(trust))

	policy := windows.WINTRUST_ACTION_GENERIC_VERIFY_V2
	verified := windows.WinVerifyTrustEx(windows.InvalidHWND, &policy, &trust)
	trust.StateAction = windows.WTD_STATEACTION_CLOSE
	closed := windows.WinVerifyTrustEx(windows.InvalidHWND, &policy, &trust)

	if verified != nil {
		return verified
	}

	return closed
}
