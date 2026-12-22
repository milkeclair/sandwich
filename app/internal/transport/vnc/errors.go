package vnc

import "errors"

// ErrProtocol は受信した画面を安全に組み立てられない場合に返す。
var ErrProtocol = errors.New("VNCの画面更新が不正です")
