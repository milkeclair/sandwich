package main

import "errors"

var (
	errArguments = errors.New("コマンドと引数を確認してください")
	errOrigin    = errors.New("仲介先とリリースURLを確認してください")
	errUpdate    = errors.New("更新先、版番号、公開鍵を確認してください")
	errAccess    = errors.New("更新の認証は初期の仲介先の /updates/ のみ指定できます")
	errSigning   = errors.New("更新署名鍵と公開鍵が一致しません")
	errPackage   = errors.New("配布物のサイズまたは対象を確認してください")
	errCache     = errors.New("キャッシュの内容またはパスが不正です")
	errLicense   = errors.New("ライセンス通知を確認してください")
)
