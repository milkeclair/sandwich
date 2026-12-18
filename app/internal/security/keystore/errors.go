package keystore

import "errors"

// ErrLocked は端末鍵を安全に利用できないことを示します。
var ErrLocked = errors.New("端末鍵を利用できません")
