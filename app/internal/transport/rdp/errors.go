//go:build freerdp && cgo

package rdp

import "errors"

// 初期化中の失敗を接続先の本人認証の失敗と区別する。
var (
	ErrCertificate = errors.New("RDPの接続先証明書を確認できません")
	ErrLogin       = errors.New("Windowsの本人認証が必要です")
	ErrHost        = errors.New("RDPの接続先が不正です")
	ErrStream      = errors.New("RDPの通信が終了しました")
	ErrInit        = errors.New("RDPの認証設定を初期化できません")
)
