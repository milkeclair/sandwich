//go:build !cgo || (!windows && !darwin) || ios

package codec

func encode([]byte, int, int, int) []byte { return nil }
