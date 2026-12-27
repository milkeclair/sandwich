//go:build cgo && (windows || linux)

package vp9

type accelerator struct{}

func (*accelerator) close()                             {}
func (*accelerator) convert(*Encoder, compression) bool { return false }
