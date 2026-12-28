//go:build windows && amd64

package winconsole

import (
	"context"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

const consentCompanionPrefix = `\\.\pipe\sandwich-console-consent-`

func consentCompanionPath(normal string) (string, bool) {
	if !IsLocalConsolePipePath(normal) {
		return "", false
	}

	return consentCompanionPrefix + strings.TrimPrefix(normal, pipePrefix), true
}

type ConsentCompanionListener struct {
	listener *ConsoleListener
	logon    PhysicalLogon
}

// ListenConsentCompanion prepares a separate pipe for the same pinned host and logon.
func ListenConsentCompanion(normalPath string, peer *ConsolePeer, logon PhysicalLogon) (*ConsentCompanionListener, error) {
	path, valid := consentCompanionPath(normalPath)
	if !valid || peer == nil || !windows.GetCurrentProcessToken().IsElevated() || !samePhysicalLogon(logon) {
		return nil, os.ErrPermission
	}

	user := peer.activeLogon()
	if user == "" {
		return nil, os.ErrPermission
	}

	handle, err := createLocalPipe(path, user)
	if err != nil {
		return nil, err
	}

	return &ConsentCompanionListener{listener: &ConsoleListener{handle: handle, path: path, peer: peer}, logon: logon}, nil
}

func (listener *ConsentCompanionListener) Close() error { return listener.listener.Close() }

func (listener *ConsentCompanionListener) Accept(ctx context.Context) (*ConsolePipe, error) {
	handle := listener.listener.take()
	if handle == 0 {
		return nil, os.ErrClosed
	}

	if err := acceptLocalPipe(ctx, handle); err != nil {
		_ = windows.CloseHandle(handle)

		return nil, err
	}

	return bindScopedPipe(handle, listener.listener.peer.CheckClient, func() bool { return samePhysicalLogon(listener.logon) })
}

// DialConsentCompanion keeps the separately verified helper connection in the approved physical logon.
func DialConsentCompanion(normalPath string, peer *ConsolePeer, logon PhysicalLogon) (*ConsolePipe, error) {
	path, valid := consentCompanionPath(normalPath)
	if !valid || peer == nil || !samePhysicalLogon(logon) {
		return nil, os.ErrPermission
	}

	handle, err := dialLocalPipe(path, pipeClientAccess)
	if err != nil {
		return nil, err
	}

	return bindScopedPipe(handle, peer.CheckServer, func() bool { return samePhysicalLogon(logon) })
}

func samePhysicalLogon(logon PhysicalLogon) bool {
	current, known := CurrentPhysicalLogon()

	return logon.Matches(current, known)
}
