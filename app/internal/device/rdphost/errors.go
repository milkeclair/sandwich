// Package rdphost はWindowsの標準リモートデスクトップの利用条件を確認する。
package rdphost

import "errors"

// ErrDisabled などの判定結果は現地での設定案内に使い、接続相手には送らない。
var (
	ErrSignedIn       = errors.New("現地でサインイン済みです")
	ErrDisabled       = errors.New("Windowsのリモートデスクトップが無効です")
	ErrAuthentication = errors.New("ネットワークレベル認証を必須にしてください")
	ErrPort           = errors.New("リモートデスクトップの既定ポートだけに対応しています")
	ErrStopped        = errors.New("リモートデスクトップサービスが停止しています")
	ErrUnavailable    = errors.New("リモートデスクトップの設定または状態を読み取れません")
)
