//go:build windows && amd64

package winconsole

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func protectedInstall(handle windows.Handle) bool {
	sd, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)

	return err == nil && protectedDescriptor(sd)
}

func protectedDescriptor(descriptor *windows.SECURITY_DESCRIPTOR) bool {
	owner, _, err := descriptor.Owner()
	if err != nil || !installAdministrator(owner) {
		return false
	}

	dacl, _, err := descriptor.DACL()
	if err != nil || dacl == nil {
		return false
	}

	for index := uint32(0); index < uint32(dacl.AceCount); index++ {
		if !readonlyInstallGrant(dacl, index) {
			return false
		}
	}

	return true
}

func readonlyInstallGrant(dacl *windows.ACL, index uint32) bool {
	var ace *windows.ACCESS_ALLOWED_ACE
	if windows.GetAce(dacl, index, &ace) != nil || ace == nil {
		return false
	}

	if ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 || ace.Header.AceType == windows.ACCESS_DENIED_ACE_TYPE {
		return true
	}

	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
		return false
	}

	const readonly = windows.GENERIC_READ | windows.GENERIC_EXECUTE | windows.FILE_GENERIC_READ | windows.FILE_GENERIC_EXECUTE
	if ace.Mask&^readonly == 0 {
		return true
	}

	return installAdministrator((*windows.SID)(unsafe.Pointer(&ace.SidStart)))
}

func installAdministrator(sid *windows.SID) bool {
	return sid != nil && (sid.IsWellKnown(windows.WinLocalSystemSid) || sid.IsWellKnown(windows.WinBuiltinAdministratorsSid))
}
