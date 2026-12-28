//go:build windows && amd64

package consoleagent

import (
	"io"
	"os"

	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

type consoleMode byte

const (
	consentMode consoleMode = iota + 1
	administrativeMode
)

const consoleRoundVersion = 2

type consoleRound struct {
	mode  consoleMode
	share string
	nonce uuid.UUID
}

func writeConsoleRound(dst io.Writer, round consoleRound) error {
	mode, share, nonce := round.mode, round.share, round.nonce

	shareID, err := uuid.Parse(share)
	if err != nil || shareID == uuid.Nil || shareID.String() != share || nonce == uuid.Nil || !mode.valid() {
		return os.ErrInvalid
	}

	var frame [34]byte
	frame[0], frame[1] = consoleRoundVersion, byte(mode)
	copy(frame[2:18], shareID[:])
	copy(frame[18:], nonce[:])

	n, err := dst.Write(frame[:])
	if err == nil && n != len(frame) {
		return io.ErrShortWrite
	}

	return err
}

func readConsoleRound(src io.Reader, share string) (consoleMode, string, error) {
	var frame [34]byte
	if _, err := io.ReadFull(src, frame[:]); err != nil {
		return 0, "", err
	}

	mode, nonce := consoleMode(frame[1]), uuid.UUID(frame[18:])
	if frame[0] != consoleRoundVersion || !mode.valid() || nonce == uuid.Nil {
		return 0, "", os.ErrInvalid
	}

	id := uuid.UUID(frame[2:18])
	if id == uuid.Nil || id.String() != share {
		return 0, "", os.ErrPermission
	}

	return mode, winconsole.ConsoleRoundPath(nonce), nil
}

func (mode consoleMode) valid() bool {
	return mode == consentMode || mode == administrativeMode
}
