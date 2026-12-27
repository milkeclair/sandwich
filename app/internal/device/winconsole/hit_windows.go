//go:build windows && amd64

package winconsole

import (
	"image"
	"math"

	"golang.org/x/sys/windows"
)

var (
	windowFromPhysicalPoint = user32.NewProc("WindowFromPhysicalPoint")
	getAncestor             = user32.NewProc("GetAncestor")
)

// PhysicalPointInWindow checks both the process and the root window at a physical point.
func PhysicalPointInWindow(window windows.HWND, pid uint32, point image.Point) bool {
	if window == 0 || pid == 0 || point.X < math.MinInt32 || point.X > math.MaxInt32 ||
		point.Y < math.MinInt32 || point.Y > math.MaxInt32 {
		return false
	}

	packed := uintptr(uint64(uint32(point.X)) | uint64(uint32(point.Y))<<32)

	child, _, _ := windowFromPhysicalPoint.Call(packed)
	if windowPID(windows.HWND(child)) != pid {
		return false
	}

	const rootWindow = 2 // GA_ROOT
	root, _, _ := getAncestor.Call(child, rootWindow)

	return windows.HWND(root) == window
}
