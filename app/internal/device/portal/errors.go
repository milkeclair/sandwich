//go:build linux && !android && cgo

package portal

const (
	noLogin   = "受信側のログイン状態とロック解除を確認できません。"
	noRestore = "画面選択の復元情報を確認できません。"
	noBus     = "デスクトップポータルに接続できません。"
	noSession = "画面共有セッションを作成できません。"
	noInput   = "遠隔入力デバイスを選択できません。"
	noSources = "画面選択を開始できません。"
	noGrant   = "画面共有が許可されなかったか、開始できません。"
	noDevices = "キーボードとマウスが両方とも必要です。"
	noOutput  = "共有先を特定できません。モニター全体を選択してください。"
	noSize    = "共有する画面の大きさを取得できません。"
)
