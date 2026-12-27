//go:build windows

package standby

import (
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func batch() bool {
	return winconsole.IsReceiverBatchToken(windows.GetCurrentProcessToken())
}
