// Package portal はOSに共有する画面の選択を依頼します。
package portal

import "context"

// Selection はOSに保存を依頼できる場合だけ Save を持つ。
type Selection struct {
	Token string
	Save  func(context.Context, string) error
}

// Restore は受信した要求に対応する選択だけを取り出します。
type Restore func(context.Context, string) (Selection, error)
