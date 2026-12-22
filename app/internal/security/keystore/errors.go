package keystore

import "errors"

// ErrLocked は端末鍵を安全に利用できないことを示します。
var ErrLocked = errors.New("端末鍵を利用できません")

// ErrUnavailable はOSの鍵保管サービスがまだ起動していないことを示す。
var ErrUnavailable = errors.New("鍵保管サービスを利用できません")
