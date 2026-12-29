//go:build windows && amd64

package platform

import (
	"image"
	"unsafe"
)

var getCursorInfo = user.NewProc("GetCursorInfo")

type cursorInfo struct {
	size, flags uint32
	handle      uintptr
	x, y        int32
}

const SupportsCursor = true

func Cursor() (image.Point, bool) {
	var info cursorInfo
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, _ := getCursorInfo.Call(uintptr(unsafe.Pointer(&info)))

	return image.Pt(int(info.x), int(info.y)), ok != 0 && info.flags == 1
}
