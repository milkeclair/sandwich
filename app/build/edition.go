package main

import (
	"regexp"
	"strconv"
)

const (
	keyName    = "UPDATE_PUBLIC_KEY"
	versionKey = "UPDATE_BUILD"
)

var keyPattern = regexp.MustCompile("^[0-9a-f]{64}$")

func version(raw string) bool {
	const ceiling = 2100000000
	build, err := strconv.ParseUint(raw, 10, 32)

	return err == nil && build > 0 && build <= ceiling && raw == strconv.FormatUint(build, 10)
}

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
	if (hasBuild || hasKey) && (!keyPattern.MatchString(key) || !version(build)) {
		return errUpdate
	}

	return nil
}
