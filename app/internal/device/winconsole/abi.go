//go:build windows && amd64

package winconsole

import "math"

// HRESULT is the low 32 bits returned by Win32 APIs with an HRESULT result.
func HRESULT(result uintptr) Status {
	return Status(result & math.MaxUint32)
}

type Status uint32

func (status Status) Failed() bool {
	return status > math.MaxInt32
}

// CoordinateBits encodes a signed 32-bit Windows coordinate in a syscall argument.
func CoordinateBits(value int32) uint32 {
	return uint32(int64(value) & math.MaxUint32)
}

// PackPoint encodes a signed Windows POINT passed by value.
func PackPoint(x, y int32) uint64 {
	const axisBits = 32

	return uint64(CoordinateBits(x)) | uint64(CoordinateBits(y))<<axisBits
}
