//go:build windows && amd64

package winconsole

import (
	"os"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32        = windows.NewLazySystemDLL("kernel32.dll")
	pipeClientScope = kernel32.NewProc("GetNamedPipeClientSessionId")
	pipeServerScope = kernel32.NewProc("GetNamedPipeServerSessionId")
)

// ConsolePeer は起動した相手のプロセスを、PIDの再利用から区別する。
// 渡すハンドルは起動・承認済みのプロセスから取得する。外部のPIDから選んではならない。
type ConsolePeer struct {
	mu       sync.Mutex
	process  windows.Handle
	expected pipePeer
	identify func(windows.Handle) (pipePeer, error)
}

func PinConsolePeer(process windows.Handle) (*ConsolePeer, error) {
	return pinPipePeer(process, processPeer)
}

func pinPipePeer(process windows.Handle, identify func(windows.Handle) (pipePeer, error)) (*ConsolePeer, error) {
	self := windows.CurrentProcess()
	var pinned windows.Handle

	const access = windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.SYNCHRONIZE
	if err := windows.DuplicateHandle(self, process, self, &pinned, access, false, 0); err != nil {
		return nil, err
	}

	identity, err := identify(pinned)
	if err != nil {
		_ = windows.CloseHandle(pinned)

		return nil, err
	}

	return &ConsolePeer{process: pinned, expected: identity, identify: identify}, nil
}

func (peer *ConsolePeer) Close() error {
	peer.mu.Lock()
	defer peer.mu.Unlock()

	handle := peer.process
	peer.process = 0

	if handle == 0 {
		return nil
	}

	return windows.CloseHandle(handle)
}

func (peer *ConsolePeer) activeLogon() string {
	peer.mu.Lock()
	defer peer.mu.Unlock()

	if peer.process == 0 {
		return ""
	}

	current, err := peer.identify(peer.process)
	if err != nil || !peer.expected.matches(current, windows.WTSGetActiveConsoleSessionId()) {
		return ""
	}

	return current.logon
}

// CheckClient はローカル専用に作った接続済みパイプのクライアントを確認する。
func (peer *ConsolePeer) CheckClient(pipe windows.Handle) bool {
	return peer.check(pipe, pipeIdentity{lookup: windows.GetNamedPipeClientProcessId, scope: pipeClientScope, matches: pipePeer.matches})
}

// CheckServer はローカル専用パイプに接続したときにサーバーを確認する。
func (peer *ConsolePeer) CheckServer(pipe windows.Handle) bool {
	return peer.check(pipe, pipeIdentity{lookup: windows.GetNamedPipeServerProcessId, scope: pipeServerScope, matches: pipePeer.matches})
}

type pipeIdentity struct {
	lookup  func(windows.Handle, *uint32) error
	scope   *windows.LazyProc
	matches func(pipePeer, pipePeer, uint32) bool
}

func (peer *ConsolePeer) check(pipe windows.Handle, identity pipeIdentity) bool {
	lookup, scope, matches := identity.lookup, identity.scope, identity.matches
	peer.mu.Lock()
	defer peer.mu.Unlock()

	if peer.process == 0 || pipe == 0 {
		return false
	}

	var pid uint32
	if lookup(pipe, &pid) != nil || pid != peer.expected.pid {
		return false
	}

	var session uint32

	ok, _, _ := scope.Call(uintptr(pipe), uintptr(unsafe.Pointer(&session)))
	if ok == 0 || session != peer.expected.session {
		return false
	}

	current, err := peer.identify(peer.process)

	return err == nil && matches(peer.expected, current, windows.WTSGetActiveConsoleSessionId()) && processAlive(peer.process)
}

func processPeer(process windows.Handle) (pipePeer, error) {
	return processIdentity(process, processLogon)
}

func processIdentity(process windows.Handle, identify func(windows.Handle) (string, error)) (pipePeer, error) {
	if !processAlive(process) {
		return pipePeer{}, os.ErrPermission
	}

	pid, err := windows.GetProcessId(process)
	if err != nil {
		return pipePeer{}, err
	}

	var session uint32
	if err := windows.ProcessIdToSessionId(pid, &session); err != nil {
		return pipePeer{}, err
	}

	logon, err := identify(process)

	return pipePeer{pid: pid, session: session, logon: logon}, err
}

func processAlive(process windows.Handle) bool {
	status, err := windows.WaitForSingleObject(process, 0)

	return err == nil && status == uint32(windows.WAIT_TIMEOUT)
}

func processLogon(process windows.Handle) (string, error) {
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return "", err
	}

	defer func() { _ = token.Close() }()

	groups, err := token.GetTokenGroups()
	if err != nil {
		return "", err
	}

	for _, group := range groups.AllGroups() {
		if group.Sid != nil && group.Attributes&windows.SE_GROUP_LOGON_ID == windows.SE_GROUP_LOGON_ID {
			return group.Sid.String(), nil
		}
	}

	return "", os.ErrPermission
}
