package signaling

import "errors"

// ErrAccess は本人確認を完了できなかったことを示します。
var ErrAccess = errors.New("本人確認を完了できません")
