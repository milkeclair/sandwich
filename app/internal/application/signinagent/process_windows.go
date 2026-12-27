//go:build windows && amd64

package signinagent

import (
	"context"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func startCaptureProcess(ctx context.Context, session uint32, path string, launch winconsole.PipeLaunch) (windows.Handle, windows.Handle, error) {
	job, err := newCaptureJob()
	if err != nil {
		return 0, 0, err
	}
	process, err := spawnCaptureProcess(ctx, session, path, launch, job)
	if err != nil {
		_ = windows.CloseHandle(job)
		return 0, 0, err
	}
	return process, job, nil
}

func spawnCaptureProcess(ctx context.Context, session uint32, path string, launch winconsole.PipeLaunch, job windows.Handle) (windows.Handle, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if !winconsole.IsPhysicalSignInSession(session) {
		return 0, os.ErrPermission
	}

	var source windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_DUPLICATE|windows.TOKEN_QUERY, &source); err != nil {
		return 0, err
	}
	defer source.Close()
	var token windows.Token
	const access = windows.TOKEN_QUERY | windows.TOKEN_DUPLICATE | windows.TOKEN_ASSIGN_PRIMARY | windows.TOKEN_ADJUST_SESSIONID
	if err := windows.DuplicateTokenEx(source, access, nil, windows.SecurityImpersonation, windows.TokenPrimary, &token); err != nil {
		return 0, err
	}
	defer token.Close()
	if err := windows.SetTokenInformation(token, windows.TokenSessionId, (*byte)(unsafe.Pointer(&session)), uint32(unsafe.Sizeof(session))); err != nil {
		return 0, err
	}

	var env *uint16
	if err := windows.CreateEnvironmentBlock(&env, token, false); err != nil {
		return 0, err
	}
	defer windows.DestroyEnvironmentBlock(env)

	image, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	command, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{path}, launch.Args()...)))
	if err != nil {
		return 0, err
	}
	directory, err := windows.UTF16PtrFromString(filepath.Dir(path))
	if err != nil {
		return 0, err
	}
	startup := windows.StartupInfo{Desktop: windows.StringToUTF16Ptr(`WinSta0\Winlogon`)}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	const flags = windows.CREATE_SUSPENDED | windows.CREATE_UNICODE_ENVIRONMENT
	if err := windows.CreateProcessAsUser(token, image, command, nil, nil, false, flags, env, directory, &startup, &process); err != nil {
		return 0, err
	}
	defer windows.CloseHandle(process.Thread)
	if err := windows.AssignProcessToJobObject(job, process.Process); err != nil {
		_ = windows.TerminateProcess(process.Process, 1)
		_ = windows.CloseHandle(process.Process)
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		_ = windows.CloseHandle(process.Process)
		return 0, err
	}
	if !winconsole.IsPhysicalSignInSession(session) {
		_ = windows.CloseHandle(process.Process)
		return 0, os.ErrPermission
	}
	if _, err := windows.ResumeThread(process.Thread); err != nil {
		_ = windows.CloseHandle(process.Process)
		return 0, err
	}
	return process.Process, nil
}

func newCaptureJob() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		_ = windows.CloseHandle(job)
		return 0, err
	}
	return job, nil
}
