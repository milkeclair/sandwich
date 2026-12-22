package vnc

import "errors"

// ErrProtocol は受信した画面を安全に組み立てられない場合に返す。
var ErrProtocol = errors.New("VNCの画面更新が不正です")

// ErrSecurity は指定のTLS認証方式を利用できない場合に返す。
var ErrSecurity = errors.New("WayVNCの暗号化方式を確認できません")

// ErrCertificate はTLSで接続相手を確認できなかった場合に返す。
var ErrCertificate = errors.New("WayVNCの接続先証明書を確認できません")

// ErrLogin は認証情報が無効な場合に返す。
var ErrLogin = errors.New("WayVNCの本人認証に失敗しました")
