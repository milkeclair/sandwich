//go:build windows && amd64

package standby

import (
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func physicalSignInAvailable() error {
	before := windows.WTSGetActiveConsoleSessionId()
	if before == 0 || before == ^uint32(0) {
		return errSwitching
	}

	present, known := winconsole.SessionHasUser(before)
	if err := physicalSignInState(before, windows.WTSGetActiveConsoleSessionId(), present, known); err != nil {
		return err
	}

	err := winconsole.CheckPhysicalSignInService()
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return errSwitching
	}

	return err
}

func physicalSignInState(before, after uint32, present, known bool) error {
	if before == 0 || before == ^uint32(0) || before != after || !known {
		return errSwitching
	}

	if present {
		return rdphost.ErrSignedIn
	}

	return nil
}
