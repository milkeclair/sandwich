//go:build windows && amd64

package winconsole

import (
	"image"
	"math"

	"golang.org/x/sys/windows"
)

var (
	windowAtPoint = user32.NewProc("WindowFromPhysicalPoint")
	getAncestor   = user32.NewProc("GetAncestor")
)

type WindowTarget struct {
	Window windows.HWND
	PID    uint32
}

// PointInWindow checks both the process and the root window at a physical point.
func PointInWindow(target WindowTarget, point image.Point) bool {
	window, pid := target.Window, target.PID
	if window == 0 || pid == 0 || point.X < math.MinInt32 || point.X > math.MaxInt32 ||
		point.Y < math.MinInt32 || point.Y > math.MaxInt32 {
		return false
	}

	packed := uintptr(packPoint(int32(point.X), int32(point.Y)))

	child, _, _ := windowAtPoint.Call(packed)
	if windowPID(windows.HWND(child)) != pid {
		return false
	}

	const rootWindow = 2 // GA_ROOT
	root, _, _ := getAncestor.Call(child, rootWindow)

	return windows.HWND(root) == window
}
