//go:build linux && !android && cgo

package host

const (
	noScreen = "共有する画面がありません。"
	noFrame  = "PipeWire から最初の映像を取得できません。"
)
