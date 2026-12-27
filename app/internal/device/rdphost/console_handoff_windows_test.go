//go:build windows

package rdphost

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestSessionQueryUsesTheWindowsFieldWidth(t *testing.T) {
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil {
		t.Fatal(err)
	}

	if _, ok := sessionValue[uint16](session, wtsClientProtocolType); !ok {
		t.Fatal("接続プロトコルを16ビット値として取得できなかった")
	}

	if _, ok := sessionValue[uint32](session, wtsClientProtocolType); ok {
		t.Fatal("16ビットの接続プロトコルを32ビット値として受け付けた")
	}

	if _, ok := sessionValue[uint32](session, wtsConnectState); !ok {
		t.Fatal("接続状態を32ビット値として取得できなかった")
	}
}
