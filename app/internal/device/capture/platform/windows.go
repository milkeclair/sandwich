//go:build windows && amd64

package platform

import (
	"image"
	"math"
	"sort"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"golang.org/x/sys/windows"
)

var (
	user      = windows.NewLazySystemDLL("user32.dll")
	enumerate = user.NewProc("EnumDisplayMonitors")
	lock      sync.Mutex
	found     capture.Layout
	callback  = windows.NewCallback(func(id uintptr, _ uintptr, bounds *[4]int32, _ uintptr) uintptr {
		// 前面ウィンドウの判定と同じ下位32ビットを表示IDに使う。
		monitor := uint32(id & math.MaxUint32)
		found = append(found, capture.Display{ID: monitor, Bounds: image.Rect(int(bounds[0]), int(bounds[1]), int(bounds[2]), int(bounds[3]))})

		return 1
	})
)

func Screens() capture.Layout {
	lock.Lock()
	defer lock.Unlock()
	found = nil

	ok, _, _ := enumerate.Call(0, 0, callback, 0)
	if ok == 0 {
		return nil
	}

	sort.Slice(found, func(i, j int) bool {
		first, second := found[i].Bounds.Min, found[j].Bounds.Min
		if first == (image.Point{}) || second == (image.Point{}) {
			return first != second && first == (image.Point{})
		}

		if first.X == second.X {
			return first.Y < second.Y
		}

		return first.X < second.X
	})

	return found
}
