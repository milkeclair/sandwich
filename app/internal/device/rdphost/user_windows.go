package rdphost

import "github.com/milkeclair/sandwich/app/internal/device/winconsole"

// WTSConnected はユーザーが存在しないことを保証しない。
// 名前を文字列にコピーせず、OSが返したバッファの中で空かどうかだけを見る。
func consoleUser(sessionID uint32) error {
	present, known := winconsole.SessionHasUser(sessionID)
	if !known {
		return ErrUnavailable
	}

	if present {
		return ErrSignedIn
	}

	return nil
}
