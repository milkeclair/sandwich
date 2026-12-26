package pairing

import "errors"

// ErrKey は不正な鍵や登録済みの鍵との不一致を示します。
var ErrKey = errors.New("端末鍵が一致しません")

var errNickname = errors.New("端末名を確認してください")
