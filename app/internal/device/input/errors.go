//go:build linux && !android && cgo

package input

const (
	noOutput  = "仮想入力の対象画面がありません。"
	notActive = "画面共有またはロック解除状態を確認できません。"
	noVirtual = "仮想マウスとキーボードを開始できません。"
)
