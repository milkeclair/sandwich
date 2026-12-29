//go:build (!windows || !amd64) && (!darwin || !cgo || ios)

package platform

import "image"

const SupportsCursor = false

type Pointer struct{}

func (*Pointer) Icon() string { return "" }

func (*Pointer) Read() (image.Point, bool) { return image.Point{}, false }
