//go:build freerdp && cgo

package rdp

import (
	"errors"
	"fmt"
)

// 初期化中の失敗を接続先の本人認証の失敗と区別する。
var (
	ErrCertificate = errors.New("RDPの接続先証明書を確認できません")
	ErrHostname    = fmt.Errorf("%w（名前の不一致）", ErrCertificate)
	ErrIssuer      = fmt.Errorf("%w（発行元が未信頼）", ErrCertificate)
	ErrValidity    = fmt.Errorf("%w（有効期間外）", ErrCertificate)
	ErrLogin       = errors.New("Windowsの本人認証が必要です")
	ErrHost        = errors.New("RDPの接続先が不正です")
	ErrStream      = errors.New("RDPの通信が終了しました")
	ErrInit        = errors.New("RDPの認証設定を初期化できません")
)
