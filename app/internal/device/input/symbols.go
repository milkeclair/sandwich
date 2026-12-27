package input

import "strings"

// キー配列から確定した記号だけを受け取り、任意の文字列はキー操作として扱わない。
func punctuation(code string) (rune, bool) {
	if code == "At" {
		return '@', true
	}

	text, ok := strings.CutPrefix(code, "Symbol:")
	if !ok {
		return 0, false
	}

	if text == "¥" {
		return '¥', true
	}

	if len(text) != 1 || !strings.ContainsRune("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", rune(text[0])) {
		return 0, false
	}

	return rune(text[0]), true
}
