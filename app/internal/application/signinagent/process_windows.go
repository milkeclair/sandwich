//go:build windows && amd64

package signinagent

import (
	"context"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

type workerCommand struct {
	path string
	args []string
}

func startCaptureProcess(ctx context.Context, capture desktopCapture, command workerCommand) (windows.Handle, windows.Handle, error) {
	job, err := newCaptureJob()
	if err != nil {
		return 0, 0, err
	}

	process, err := spawnCaptureProcess(ctx, workerLaunch{capture: capture, command: command, job: job})
	if err != nil {
		_ = windows.CloseHandle(job)

		return 0, 0, err
	}

	return process, job, nil
}

type workerLaunch struct {
	capture desktopCapture
	command workerCommand
	job     windows.Handle
}

func spawnCaptureProcess(ctx context.Context, launch workerLaunch) (windows.Handle, error) {
	capture := launch.capture
	if err := checkCaptureScope(ctx, capture.active); err != nil {
		return 0, err
	}

	token, err := captureToken(capture.session)
	if err != nil {
		return 0, err
	}

	defer func() { _ = token.Close() }()

	process, err := createSuspendedCapture(token, launch.command)
	if err != nil {
		return 0, err
	}

	defer func() { _ = windows.CloseHandle(process.Thread) }()

	if err := attachCaptureJob(launch.job, process.Process); err != nil {
		return 0, err
	}

	if err := resumeCapture(ctx, capture.active, process.Thread); err != nil {
		_ = windows.CloseHandle(process.Process)

		return 0, err
	}

	return process.Process, nil
}

func attachCaptureJob(job, process windows.Handle) error {
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		_ = windows.TerminateProcess(process, 1)
		_ = windows.CloseHandle(process)

		return err
	}

	return nil
}

func captureToken(session uint32) (windows.Token, error) {
	var source windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_DUPLICATE|windows.TOKEN_QUERY, &source); err != nil {
		return 0, err
	}

	defer func() { _ = source.Close() }()

	var token windows.Token

	const access = windows.TOKEN_QUERY | windows.TOKEN_DUPLICATE | windows.TOKEN_ASSIGN_PRIMARY | windows.TOKEN_ADJUST_SESSIONID
	if err := windows.DuplicateTokenEx(source, access, nil, windows.SecurityImpersonation, windows.TokenPrimary, &token); err != nil {
		return 0, err
	}

	if err := windows.SetTokenInformation(token, windows.TokenSessionId, (*byte)(unsafe.Pointer(&session)), uint32(unsafe.Sizeof(session))); err != nil {
		_ = token.Close()

		return 0, err
	}

	return token, nil
}

type captureCommand struct {
	image, command, directory *uint16
}

func captureCommandLine(path string, args []string) (captureCommand, error) {
	image, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return captureCommand{}, err
	}

	command, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{path}, args...)))
	if err != nil {
		return captureCommand{}, err
	}

	directory, err := windows.UTF16PtrFromString(filepath.Dir(path))
	if err != nil {
		return captureCommand{}, err
	}

	return captureCommand{image: image, command: command, directory: directory}, nil
}

func createSuspendedCapture(token windows.Token, worker workerCommand) (windows.ProcessInformation, error) {
	path, args := worker.path, worker.args

	var environment *uint16
	if err := windows.CreateEnvironmentBlock(&environment, token, false); err != nil {
		return windows.ProcessInformation{}, err
	}

	defer func() { _ = windows.DestroyEnvironmentBlock(environment) }()

	command, err := captureCommandLine(path, args)
	if err != nil {
		return windows.ProcessInformation{}, err
	}

	startup := windows.StartupInfo{Desktop: windows.StringToUTF16Ptr(`WinSta0\Winlogon`)}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation

	const flags = windows.CREATE_SUSPENDED | windows.CREATE_UNICODE_ENVIRONMENT
	if err := windows.CreateProcessAsUser(token, command.image, command.command, nil, nil, false, flags, environment, command.directory, &startup, &process); err != nil {
		return windows.ProcessInformation{}, err
	}

	return process, nil
}

func checkCaptureScope(ctx context.Context, active func() bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !active() {
		return os.ErrPermission
	}

	return nil
}

func resumeCapture(ctx context.Context, active func() bool, thread windows.Handle) error {
	if err := checkCaptureScope(ctx, active); err != nil {
		return err
	}

	_, err := windows.ResumeThread(thread)

	return err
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
