//go:build windows && amd64

package standby

import (
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func consoleAvailable() error {
	before := windows.WTSGetActiveConsoleSessionId()
	if before == 0 || before == ^uint32(0) {
		return errSwitching
	}

	present, known := winconsole.SessionHasUser(before)
	if err := consoleLoginState(consoleSnapshot{id: before, present: present, known: known}, windows.WTSGetActiveConsoleSessionId()); err != nil {
		return err
	}

	err := winconsole.CheckLoginService()
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return errSwitching
	}

	return err
}

type consoleSnapshot struct {
	id             uint32
	present, known bool
}

func consoleLoginState(snapshot consoleSnapshot, after uint32) error {
	before, present, known := snapshot.id, snapshot.present, snapshot.known
	if before == 0 || before == ^uint32(0) || before != after || !known {
		return errSwitching
	}

	if present {
		return rdphost.ErrSignedIn
	}

	return nil
}
