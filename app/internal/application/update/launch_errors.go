//go:build !android

package update

import "errors"

var errLaunch = errors.New("新版の起動を確認できません")
