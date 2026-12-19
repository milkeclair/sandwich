package update

import "errors"

var (
	errLaunch  = errors.New("新版の起動を確認できません")
	errInvalid = errors.New("更新情報を検証できません")
	errFetch   = errors.New("更新を取得できません")
)
