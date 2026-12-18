//go:build linux && !android && cgo

package host

const (
	noWayland = "Linux で画面を共有するには Wayland が必要です。"
	noScreen  = "共有する画面がありません。"
	noFrame   = "PipeWire から最初の映像を取得できません。"
)
