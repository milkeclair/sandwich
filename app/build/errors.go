package main

import "errors"

var (
	errArguments = errors.New("コマンドと引数を確認してください")
	errOrigin    = errors.New("旧配布用の環境変数を解除してください")
	errUpdate    = errors.New("版番号と公開鍵を確認してください")
	errSigning   = errors.New("更新署名鍵と公開鍵が一致しません")
	errPackage   = errors.New("配布物のサイズまたは対象を確認してください")
	errCache     = errors.New("キャッシュの内容またはパスが不正です")
	errLicense   = errors.New("ライセンス通知を確認してください")
)
