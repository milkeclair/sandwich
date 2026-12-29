//go:build !darwin || ios || !cgo

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func monitorViewer(application.Window, string)                       {}
func (*runtimeState) pointerRequest(application.Window, string) bool { return false }
