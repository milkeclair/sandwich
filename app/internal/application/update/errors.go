package update

import "errors"

var (
	errInvalid = errors.New("更新情報を検証できません")
	errFetch   = errors.New("更新を取得できません")
)
