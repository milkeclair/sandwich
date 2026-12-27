//go:build windows && amd64

package consoleagent

import (
	"testing"
	"unsafe"
)

func TestShellExecuteLayout(t *testing.T) {
	var info shellExecuteInfo
	if unsafe.Sizeof(info) != 112 || unsafe.Offsetof(info.process) != 104 {
		t.Fatal("SHELLEXECUTEINFOW の amd64 レイアウトが一致しない")
	}
}
