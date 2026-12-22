package peer

import "errors"

// ErrClosed は復旧用の通信が利用できなくなったことを示す。
var ErrClosed = errors.New("復旧用の接続が終了しました")

// ErrName は証明書の照合名を受け渡せない場合に返す。
var ErrName = errors.New("RDPの証明書の照合名が不正です")
