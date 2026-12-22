package peer

import "errors"

// ErrClosed は復旧用の通信が利用できなくなったことを示す。
var ErrClosed = errors.New("復旧用の接続が終了しました")
