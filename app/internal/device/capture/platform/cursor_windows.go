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

type Pointer struct {
	handle uintptr
	icon   string
}

func (p *Pointer) Icon() string { return p.icon }

func (p *Pointer) Read() (image.Point, bool) {
	var info cursorInfo
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, _ := getCursorInfo.Call(uintptr(unsafe.Pointer(&info)))

	if ok == 0 || info.flags != 1 {
		return image.Point{}, false
	}

	if info.handle != p.handle {
		p.handle = info.handle
		p.icon = cursorIcon(info.handle)
	}

	return image.Pt(int(info.x), int(info.y)), true
}
