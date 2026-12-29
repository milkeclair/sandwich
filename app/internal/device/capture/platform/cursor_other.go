//go:build (!windows || !amd64) && (!darwin || !cgo || ios)

package platform

import "image"

const SupportsCursor = false

func Cursor() (image.Point, bool) { return image.Point{}, false }
