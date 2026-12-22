//go:build !android && (!cgo || (!windows && !darwin && !linux) || ios)

package codec

func encode([]byte, int, int, int) []byte { return nil }
