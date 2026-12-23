//go:build !android && (!cgo || (!windows && !darwin && !linux) || ios)

package codec

import "image"

func encode(*image.RGBA, layout) []byte { return nil }
