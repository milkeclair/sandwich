// Package deviceid は端末の公開鍵を接続先の表記に変換します。
package deviceid

import "crypto/sha256"

const alphabet = "ABCDEFGHJKMNPQRT"

// Pattern は入力の正規化後に使う端末IDの形式です。
const Pattern = `[ABCDEFGHJKMNPQRT]{4}(-[ABCDEFGHJKMNPQRT]{4}){2}`

// FromKey は SHA-256 の先頭48ビットを4文字ずつ区切ります。
func FromKey(key []byte) string {
	digest := sha256.Sum256(key)

	var letters [12]byte
	for i, b := range digest[:6] {
		letters[2*i] = alphabet[b>>4]
		letters[2*i+1] = alphabet[b&15]
	}

	return string(letters[:4]) + "-" + string(letters[4:8]) + "-" + string(letters[8:])
}
