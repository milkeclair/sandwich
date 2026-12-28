package main

import (
	"regexp"

	"github.com/milkeclair/sandwich/signaling/version"
)

const (
	keyName    = "UPDATE_PUBLIC_KEY"
	versionKey = "UPDATE_VERSION"
)

var keyPattern = regexp.MustCompile("^[0-9a-f]{64}$")

type lookup func(string) (string, bool)

func checkEdition(get lookup) error {
	// 旧配布設定が残ったジョブでは、意図しない配布元を持つ実行ファイルを作らない。
	for _, name := range []string{"EDITION", "DEFAULT_SIGNALING_URL", "RELEASES_URL", "UPDATE_URL", "UPDATE_ACCESS"} {
		if _, ok := get(name); ok {
			return errOrigin
		}
	}

	key, hasKey := get(keyName)

	build, hasBuild := get(versionKey)
	if (hasBuild || hasKey) && (!keyPattern.MatchString(key) || version.Code(build) == 0) {
		return errUpdate
	}

	return nil
}
