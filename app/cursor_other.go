//go:build (!darwin && !windows && !linux) || android || ios || !cgo

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func (cursorPoint) move(application.Window) {}
