//go:build windows && amd64

package winconsole

import (
	"crypto/rand"
	"errors"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestLocalPipePeer(t *testing.T) {
	peer, err := PinConsolePeer(windows.CurrentProcess())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = peer.Close() })

	if !sameConsole(peer.expected.session, windows.WTSGetActiveConsoleSessionId()) {
		t.Skip("物理コンソールのユーザーセッションが必要")
	}

	server, client := connectTestPipe(t, peer.expected.logon)

	if !peer.CheckClient(server) || !peer.CheckServer(client) {
		t.Fatal("同じコンソールの起動済みプロセスを照合できなかった")
	}

	peer.expected.pid++
	if peer.CheckClient(server) || peer.CheckServer(client) {
		t.Fatal("異なる PID を受け付けた")
	}

	peer.expected.pid--

	if err := peer.Close(); err != nil {
		t.Fatal(err)
	}

	if peer.CheckClient(server) || peer.CheckServer(client) {
		t.Fatal("監視ハンドルを閉じた後も接続元を許可した")
	}
}

func connectTestPipe(t *testing.T, logon string) (windows.Handle, windows.Handle) {
	t.Helper()

	server, name := testLocalPipe(t, logon)

	client, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil,
		windows.OPEN_EXISTING, windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = windows.CloseHandle(client) })

	if err := windows.ConnectNamedPipe(server, nil); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		t.Fatal(err)
	}

	return server, client
}

func testLocalPipe(t *testing.T, logon string) (windows.Handle, *uint16) {
	t.Helper()

	name, err := windows.UTF16PtrFromString(`\\.\pipe\sandwich-console-test-` + rand.Text())
	if err != nil {
		t.Fatal(err)
	}

	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;" + logon + ")")
	if err != nil {
		t.Fatal(err)
	}

	attributes := windows.SecurityAttributes{SecurityDescriptor: descriptor}
	attributes.Length = uint32(unsafe.Sizeof(attributes))

	server, err := windows.CreateNamedPipe(name,
		windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_FIRST_PIPE_INSTANCE,
		windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 512, 512, 0, &attributes)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = windows.CloseHandle(server) })

	return server, name
}
