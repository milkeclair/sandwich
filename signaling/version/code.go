// Package version は公開タグを比較し、Android 用の版番号を求めます。
package version

import (
	"strconv"
	"strings"
)

// Code は v0.0.0 を 1 とし、形式が不正な場合だけ 0 を返します。
func Code(tag string) int {
	const radix = 1000
	raw, ok := strings.CutPrefix(tag, "v")
	parts := strings.Split(raw, ".")
	if !ok || len(parts) != 3 {
		return 0
	}
	code := 0
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n >= radix || strconv.Itoa(n) != part {
			return 0
		}
		code = code*radix + n
	}
	return code + 1
}
