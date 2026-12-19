//go:build android

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// Android では Activity 側で更新を処理する。
type updater struct{}

func (*updater) stop()                                                    {}
func (*updater) handle(string, application.Window, *application.App) bool { return false }
