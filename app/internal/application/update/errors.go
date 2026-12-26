package update

import "errors"

var (
	errInvalid = errors.New("更新情報を検証できません")
	errAccess  = errors.New("更新用の本人確認が必要です")
	errOrigin  = errors.New("更新用の接続先と一致しません")
	errFetch   = errors.New("更新を取得できません")
)
