package wailsapi

import (
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const recoveryFile = "standby.lock"

// 強制終了後もファイルは残るため、存在だけでは復旧受付の稼働を判定できない。
// このロックは待機時間の判断だけに使い、受付の排他は常に receiver.lock で行う。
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
