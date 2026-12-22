package signaling

import "errors"

// ErrAccess は本人確認を完了できなかったことを示します。
var ErrAccess = errors.New("本人確認を完了できません")

// ErrRegistration は再接続の根拠になった端末登録がなくなったことを示す。
var ErrRegistration = errors.New("再接続先の登録が解除されました")
