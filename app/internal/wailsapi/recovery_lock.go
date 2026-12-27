package wailsapi

import (
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const recoveryFile = "standby.lock"

// 強制終了後もファイルは残るため、存在だけでは復旧受付の稼働を判定できない。
// 通常受付と復旧受付の排他には receiver.lock、引き継ぎの準備には handoff.lock を使う。
func recovering(dir *os.Root) bool {
	file, err := dir.OpenFile(recoveryFile, os.O_RDWR, 0)
	if err != nil {
		return false
	}

	defer func() { _ = file.Close() }()

	return errors.Is(lockReceiver(file), signaling.ErrInUse)
}

func markRecovery(dir *os.Root) (*os.File, error) {
	file, err := dir.OpenFile(recoveryFile, os.O_RDWR|os.O_CREATE, privateFile)
	if err != nil {
		return nil, err
	}

	if err = lockReceiver(file); err != nil {
		_ = file.Close()

		return nil, err
	}

	return file, nil
}
