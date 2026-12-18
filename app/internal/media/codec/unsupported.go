//go:build !cgo || (!windows && !darwin && !linux) || ios || android

package codec

func encode([]byte, int, int, int) []byte { return nil }
